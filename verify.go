package machinedb

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha512"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	// DeletionCertificateDomain is the exact domain-separation prefix hashed into canonical_payload_sha384.
	DeletionCertificateDomain = "machinedb.deletion-certificate.v1\x00"
	// DeletionCertificatePQDomain is the prefix prepended before the 48-byte SHA-384 digest for AWS KMS ML_DSA_87 signing.
	DeletionCertificatePQDomain = "machinedb.deletion-certificate.v1.ml-dsa\x00"
)

// CertificateVerificationReport summarizes offline verification of a DeletionCertificateV1.
type CertificateVerificationReport struct {
	CertificateVersion         string                 `json:"certificate_version"`
	DeletionID                 string                 `json:"deletion_id"`
	CanonicalPayloadSHA384     string                 `json:"canonical_payload_sha384"`
	DigestVerified             bool                   `json:"digest_verified"`
	ClassicalSignaturePresent  bool                   `json:"classical_signature_present"`
	ClassicalSignatureVerified bool                   `json:"classical_signature_verified"`
	ClassicalKeyID             string                 `json:"classical_key_id,omitempty"`
	PQSignaturePresent         bool                   `json:"pq_signature_present"`
	PQKeyID                    string                 `json:"pq_key_id,omitempty"`
	Composition                *DeletionCompositionV1 `json:"composition,omitempty"`
}

// BuildDeletionCertificatePreimage serializes the exact canonical bytes hashed into canonical_payload_sha384.
func BuildDeletionCertificatePreimage(cert *DeletionCertificateV1) ([]byte, error) {
	if cert == nil {
		return nil, errors.New("machinedb: deletion certificate is nil")
	}
	purgedAt, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(cert.PurgedAt))
	if err != nil {
		return nil, fmt.Errorf("machinedb: invalid purged_at timestamp: %w", err)
	}
	fields := []string{
		cert.CertificateVersion,
		cert.DeletionID,
		cert.TargetRef,
		cert.ReasonCode,
		cert.CommitRecordHash,
	}
	buf := make([]byte, 0, len(DeletionCertificateDomain)+128)
	buf = append(buf, DeletionCertificateDomain...)
	var lenBuf [4]byte
	for _, field := range fields {
		binary.BigEndian.PutUint32(lenBuf[:], uint32(len(field)))
		buf = append(buf, lenBuf[:]...)
		buf = append(buf, field...)
	}
	var u64Buf [8]byte
	binary.BigEndian.PutUint64(u64Buf[:], cert.CommitSequence)
	buf = append(buf, u64Buf[:]...)
	binary.BigEndian.PutUint64(u64Buf[:], cert.DeletionLedgerWatermark)
	buf = append(buf, u64Buf[:]...)
	binary.BigEndian.PutUint64(u64Buf[:], uint64(purgedAt.Unix()))
	buf = append(buf, u64Buf[:]...)
	var u32Buf [4]byte
	binary.BigEndian.PutUint32(u32Buf[:], uint32(purgedAt.Nanosecond()))
	buf = append(buf, u32Buf[:]...)
	return buf, nil
}

// ComputeDeletionCertificateSHA384 independently computes the lowercase hex SHA-384 digest.
func ComputeDeletionCertificateSHA384(cert *DeletionCertificateV1) (string, error) {
	preimage, err := BuildDeletionCertificatePreimage(cert)
	if err != nil {
		return "", err
	}
	sum := sha512.Sum384(preimage)
	return hex.EncodeToString(sum[:]), nil
}

// PQSigningMessageBytes returns the exact RAW message signed by AWS KMS ML_DSA_87 (ML_DSA_SHAKE_256).
func PQSigningMessageBytes(cert *DeletionCertificateV1) ([]byte, error) {
	if cert == nil {
		return nil, errors.New("machinedb: deletion certificate is nil")
	}
	digestBytes, err := hex.DecodeString(strings.TrimSpace(cert.CanonicalPayloadSHA384))
	if err != nil || len(digestBytes) != 48 {
		return nil, errors.New("machinedb: malformed canonical_payload_sha384 hex digest")
	}
	out := make([]byte, 0, len(DeletionCertificatePQDomain)+len(digestBytes))
	out = append(out, DeletionCertificatePQDomain...)
	out = append(out, digestBytes...)
	return out, nil
}

// VerifyDeletionCertificate verifies a DeletionCertificateV1 completely offline.
// When ecdsaPublicKeyPEM is non-empty, also verifies the AWS KMS ECDSA_SHA_384 ASN.1 DER signature.
func VerifyDeletionCertificate(cert *DeletionCertificateV1, ecdsaPublicKeyPEM string) (*CertificateVerificationReport, error) {
	preimage, err := BuildDeletionCertificatePreimage(cert)
	if err != nil {
		return nil, err
	}
	expectedBytes, err := hex.DecodeString(strings.TrimSpace(cert.CanonicalPayloadSHA384))
	if err != nil || len(expectedBytes) != 48 {
		return nil, errors.New("machinedb: malformed canonical_payload_sha384 hex digest")
	}
	computed := sha512.Sum384(preimage)
	if subtle.ConstantTimeCompare(expectedBytes, computed[:]) != 1 {
		return nil, errors.New("machinedb: canonical_payload_sha384 digest mismatch")
	}

	classicalKeyID, _ := cert.Signature["key_id"].(string)
	pqKeyID, _ := cert.PQSignature["key_id"].(string)
	classicalVerified := false

	if strings.TrimSpace(ecdsaPublicKeyPEM) != "" {
		if len(cert.Signature) == 0 {
			return nil, errors.New("machinedb: certificate does not carry a classical KMS signature")
		}
		alg, _ := cert.Signature["algorithm"].(string)
		if !strings.EqualFold(alg, "ECDSA_SHA_384") {
			return nil, fmt.Errorf("machinedb: unsupported classical signature algorithm %q", alg)
		}
		sigB64, _ := cert.Signature["signature_b64"].(string)
		sigDER, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sigB64))
		if err != nil {
			return nil, fmt.Errorf("machinedb: malformed base64 signature: %w", err)
		}
		block, _ := pem.Decode([]byte(ecdsaPublicKeyPEM))
		if block == nil {
			return nil, errors.New("machinedb: invalid PEM public key")
		}
		parsedPub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("machinedb: parse SPKI public key: %w", err)
		}
		ecPub, ok := parsedPub.(*ecdsa.PublicKey)
		if !ok || ecPub.Curve != elliptic.P384() {
			return nil, errors.New("machinedb: public key must be an ECDSA P-384 key")
		}
		if !ecdsa.VerifyASN1(ecPub, computed[:], sigDER) {
			return nil, errors.New("machinedb: ECDSA-P384 signature verification failed")
		}
		classicalVerified = true
	}

	return &CertificateVerificationReport{
		CertificateVersion:         cert.CertificateVersion,
		DeletionID:                 cert.DeletionID,
		CanonicalPayloadSHA384:     hex.EncodeToString(computed[:]),
		DigestVerified:             true,
		ClassicalSignaturePresent:  len(cert.Signature) > 0,
		ClassicalSignatureVerified: classicalVerified,
		ClassicalKeyID:             classicalKeyID,
		PQSignaturePresent:         len(cert.PQSignature) > 0,
		PQKeyID:                    pqKeyID,
		Composition:                cert.Composition,
	}, nil
}
