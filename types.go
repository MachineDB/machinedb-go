package machinedb

import "encoding/json"

// Bool returns a pointer to v, useful for optional boolean fields such as RecallRequest.IncludeProvenance.
func Bool(v bool) *bool {
	return &v
}

// --- v1 Types ---

type CapabilityDescriptor struct {
	Name            string         `json:"name"`
	State           string         `json:"state"`
	ContractVersion string         `json:"contract_version"`
	WeakerGuarantee *string        `json:"weaker_guarantee,omitempty"`
	Limits          map[string]any `json:"limits,omitempty"`
}

type CapabilitiesResponse struct {
	ContractVersion string                 `json:"contract_version"`
	TenantIsolation string                 `json:"tenant_isolation"`
	Capabilities    []CapabilityDescriptor `json:"capabilities"`
}

type EpisodeSource struct {
	Kind      string  `json:"kind"`
	Reference *string `json:"reference,omitempty"`
}

type EpisodeIngestRequest struct {
	ScopeKey    string            `json:"scope_key"`
	Actor       string            `json:"actor"`
	ContentType string            `json:"content_type"`
	Content     any               `json:"content"`
	EventTime   string            `json:"event_time"`
	Source      EpisodeSource     `json:"source"`
	Metadata    map[string]string `json:"metadata"`
}

type EpisodeIngestReceipt struct {
	ContractVersion  string `json:"contract_version"`
	EpisodeID        string `json:"episode_id"`
	OperationID      string `json:"operation_id"`
	ProcessingState  string `json:"processing_state"`
	// Deprecated: Use ProcessingState. Populated automatically on JSON unmarshal for backward compatibility.
	State            string `json:"-"`
	Replayed         bool   `json:"replayed"`
	ConsistencyToken string `json:"consistency_token"`
	AcceptedAt       string `json:"accepted_at,omitempty"`
}

func (r *EpisodeIngestReceipt) UnmarshalJSON(data []byte) error {
	type wire struct {
		ContractVersion  string `json:"contract_version"`
		EpisodeID        string `json:"episode_id"`
		OperationID      string `json:"operation_id"`
		ProcessingState  string `json:"processing_state"`
		State            string `json:"state"`
		Replayed         bool   `json:"replayed"`
		ConsistencyToken string `json:"consistency_token"`
		AcceptedAt       string `json:"accepted_at,omitempty"`
	}
	var w wire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	state := w.ProcessingState
	if state == "" {
		state = w.State
	}
	r.ContractVersion = w.ContractVersion
	r.EpisodeID = w.EpisodeID
	r.OperationID = w.OperationID
	r.ProcessingState = state
	r.State = state
	r.Replayed = w.Replayed
	r.ConsistencyToken = w.ConsistencyToken
	r.AcceptedAt = w.AcceptedAt
	return nil
}

func (r EpisodeIngestReceipt) MarshalJSON() ([]byte, error) {
	type wire struct {
		ContractVersion  string `json:"contract_version"`
		EpisodeID        string `json:"episode_id"`
		OperationID      string `json:"operation_id"`
		ProcessingState  string `json:"processing_state"`
		Replayed         bool   `json:"replayed"`
		ConsistencyToken string `json:"consistency_token"`
		AcceptedAt       string `json:"accepted_at,omitempty"`
	}
	state := r.ProcessingState
	if state == "" {
		state = r.State
	}
	return json.Marshal(wire{
		ContractVersion:  r.ContractVersion,
		EpisodeID:        r.EpisodeID,
		OperationID:      r.OperationID,
		ProcessingState:  state,
		Replayed:         r.Replayed,
		ConsistencyToken: r.ConsistencyToken,
		AcceptedAt:       r.AcceptedAt,
	})
}

type OperationStatusResponse struct {
	ContractVersion     string                 `json:"contract_version"`
	OperationID         string                 `json:"operation_id"`
	ProcessingState     string                 `json:"processing_state"`
	// Deprecated: Use ProcessingState. Populated automatically on JSON unmarshal for backward compatibility.
	State               string                 `json:"-"`
	UpdatedAt           string                 `json:"updated_at"`
	ConsistencyToken    *string                `json:"consistency_token,omitempty"`
	DeletionCertificate *DeletionCertificateV1 `json:"deletion_certificate,omitempty"`
}

func (r *OperationStatusResponse) UnmarshalJSON(data []byte) error {
	type wire struct {
		ContractVersion     string                 `json:"contract_version"`
		OperationID         string                 `json:"operation_id"`
		ProcessingState     string                 `json:"processing_state"`
		State               string                 `json:"state"`
		UpdatedAt           string                 `json:"updated_at"`
		ConsistencyToken    *string                `json:"consistency_token,omitempty"`
		DeletionCertificate *DeletionCertificateV1 `json:"deletion_certificate,omitempty"`
	}
	var w wire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	state := w.ProcessingState
	if state == "" {
		state = w.State
	}
	r.ContractVersion = w.ContractVersion
	r.OperationID = w.OperationID
	r.ProcessingState = state
	r.State = state
	r.UpdatedAt = w.UpdatedAt
	r.ConsistencyToken = w.ConsistencyToken
	r.DeletionCertificate = w.DeletionCertificate
	return nil
}

func (r OperationStatusResponse) MarshalJSON() ([]byte, error) {
	type wire struct {
		ContractVersion     string                 `json:"contract_version"`
		OperationID         string                 `json:"operation_id"`
		ProcessingState     string                 `json:"processing_state"`
		UpdatedAt           string                 `json:"updated_at"`
		ConsistencyToken    *string                `json:"consistency_token,omitempty"`
		DeletionCertificate *DeletionCertificateV1 `json:"deletion_certificate,omitempty"`
	}
	state := r.ProcessingState
	if state == "" {
		state = r.State
	}
	return json.Marshal(wire{
		ContractVersion:     r.ContractVersion,
		OperationID:         r.OperationID,
		ProcessingState:     state,
		UpdatedAt:           r.UpdatedAt,
		ConsistencyToken:    r.ConsistencyToken,
		DeletionCertificate: r.DeletionCertificate,
	})
}

// ReadPurposeOptions attaches purpose-bound privacy and minimum-data release headers
// (`X-MachineDB-*`) to recall requests.
type ReadPurposeOptions struct {
	ReadPurpose       string
	MaxClassification string
	ReleaseMode       string
	MaxReleaseBytes   int
	RedactFields      []string
}

type RecallRequest struct {
	Query             string   `json:"query"`
	ScopeKeys         []string `json:"scope_keys"`
	ValidAt           *string  `json:"valid_at,omitempty"`
	SystemAt          *string  `json:"system_at,omitempty"`
	MaxCandidates     int      `json:"max_candidates,omitempty"`
	MaxSegments       int      `json:"max_segments,omitempty"`
	MaxContextTokens  int      `json:"max_context_tokens,omitempty"`
	Consistency       string   `json:"consistency,omitempty"`
	ReadAfter         *string  `json:"read_after,omitempty"`
	// IncludeProvenance defaults to true when nil. Use Bool(false) to explicitly omit provenance.
	IncludeProvenance *bool    `json:"include_provenance"`
}

type RecallSourceRef struct {
	SourceID      string `json:"source_id"`
	SourceVersion string `json:"source_version"`
}

type RecallSegment struct {
	SegmentID       string            `json:"segment_id"`
	Boundary        string            `json:"boundary"`
	ScopeKey        string            `json:"scope_key,omitempty"`
	ContentType     string            `json:"content_type,omitempty"`
	Content         any               `json:"content"`
	Classification  string            `json:"classification,omitempty"`
	Score           *float64          `json:"score,omitempty"`
	EstimatedTokens int               `json:"estimated_tokens,omitempty"`
	SourceRefs      []RecallSourceRef `json:"source_refs,omitempty"`
	ConflictGroup   *string           `json:"conflict_group,omitempty"`
	// Deprecated: Use SourceRefs.
	Provenance      []map[string]any  `json:"provenance,omitempty"`
}

type RecallTiming struct {
	TotalMS uint64 `json:"total_ms"`
}

type RecallResponse struct {
	ContractVersion string          `json:"contract_version"`
	RecallID        string          `json:"recall_id"`
	Consistency     string          `json:"consistency"`
	SourceCutToken  string          `json:"source_cut_token"`
	Segments        []RecallSegment `json:"segments"`
	SuppressedCount *uint64         `json:"suppressed_count,omitempty"`
	Timing          RecallTiming    `json:"timing"`
}

type MutationRequest struct {
	TargetRef       string  `json:"target_ref"`
	ReasonCode      string  `json:"reason_code"`
	ExpectedVersion *string `json:"expected_version,omitempty"`
}

type CloudBackupPurgeLedgerV1 struct {
	RecordedInControlPlane bool    `json:"recorded_in_control_plane"`
	ReplayEnforcedOnRestore bool   `json:"replay_enforced_on_restore"`
	LatestBackupID         *string `json:"latest_backup_id,omitempty"`
	LatestBackupAt         *string `json:"latest_backup_at,omitempty"`
	VerifiedAt             string  `json:"verified_at"`
}

type DeletionCompositionV1 struct {
	EnginePurge            string                    `json:"engine_purge"`
	ProjectionDrain        string                    `json:"projection_drain"`
	ReceiptLedger          string                    `json:"receipt_ledger"`
	ExternalDeletionLedger string                    `json:"external_deletion_ledger"`
	CloudBackupLedger      *CloudBackupPurgeLedgerV1 `json:"cloud_backup_ledger,omitempty"`
}

type DeletionCertificateV1 struct {
	CertificateVersion      string                 `json:"certificate_version"`
	DeletionID              string                 `json:"deletion_id"`
	TargetRef               string                 `json:"target_ref"`
	ReasonCode              string                 `json:"reason_code"`
	CommitSequence          uint64                 `json:"commit_sequence"`
	CommitRecordHash        string                 `json:"commit_record_hash"`
	DeletionLedgerWatermark uint64                 `json:"deletion_ledger_watermark"`
	PurgedAt                string                 `json:"purged_at"`
	CanonicalPayloadSHA384  string                 `json:"canonical_payload_sha384"`
	Signature               map[string]any         `json:"signature,omitempty"`
	PQSignature             map[string]any         `json:"pq_signature,omitempty"`
	Composition             *DeletionCompositionV1 `json:"composition,omitempty"`
}

type MutationReceipt struct {
	ContractVersion     string                 `json:"contract_version"`
	OperationID         string                 `json:"operation_id"`
	ProcessingState     string                 `json:"processing_state"`
	// Deprecated: Use ProcessingState. Populated automatically on JSON unmarshal for backward compatibility.
	State               string                 `json:"-"`
	ConsistencyToken    string                 `json:"consistency_token"`
	DeletionCertificate *DeletionCertificateV1 `json:"deletion_certificate,omitempty"`
}

func (r *MutationReceipt) UnmarshalJSON(data []byte) error {
	type wire struct {
		ContractVersion     string                 `json:"contract_version"`
		OperationID         string                 `json:"operation_id"`
		ProcessingState     string                 `json:"processing_state"`
		State               string                 `json:"state"`
		ConsistencyToken    string                 `json:"consistency_token"`
		DeletionCertificate *DeletionCertificateV1 `json:"deletion_certificate,omitempty"`
	}
	var w wire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	state := w.ProcessingState
	if state == "" {
		state = w.State
	}
	r.ContractVersion = w.ContractVersion
	r.OperationID = w.OperationID
	r.ProcessingState = state
	r.State = state
	r.ConsistencyToken = w.ConsistencyToken
	r.DeletionCertificate = w.DeletionCertificate
	return nil
}

func (r MutationReceipt) MarshalJSON() ([]byte, error) {
	type wire struct {
		ContractVersion     string                 `json:"contract_version"`
		OperationID         string                 `json:"operation_id"`
		State               string                 `json:"state"`
		ConsistencyToken    string                 `json:"consistency_token"`
		DeletionCertificate *DeletionCertificateV1 `json:"deletion_certificate,omitempty"`
	}
	state := r.ProcessingState
	if state == "" {
		state = r.State
	}
	return json.Marshal(wire{
		ContractVersion:     r.ContractVersion,
		OperationID:         r.OperationID,
		State:               state,
		ConsistencyToken:    r.ConsistencyToken,
		DeletionCertificate: r.DeletionCertificate,
	})
}

// --- v2 Explain Types ---

type CapabilitiesV2Response struct {
	ContractVersion string         `json:"contract_version"`
	Profile         string         `json:"profile,omitempty"`
	Operations      map[string]any `json:"operations,omitempty"`
}

type ExplainV2Target struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type ExplainV2Request struct {
	ContractVersion string          `json:"contract_version"`
	Target          ExplainV2Target `json:"target"`
	VersionRef      string          `json:"version_ref"`
	MaxRelated      int             `json:"max_related"`
	MaxOutputBytes  int             `json:"max_output_bytes"`
}

type ExplainV2Response map[string]any

// --- v2 M3 Semantic Transactions, Belief Lifecycle & Branches ---

type ProposalRequest struct {
	ScopeKey             string   `json:"scope_key,omitempty"`
	BranchID             string   `json:"branch_id,omitempty"`
	IdempotencyKey       string   `json:"idempotency_key,omitempty"`
	Kind                 string   `json:"kind"`
	ClaimKey             string   `json:"claim_key,omitempty"`
	TargetRef            string   `json:"target_ref"`
	PredecessorRef       string   `json:"predecessor_ref,omitempty"`
	EvidenceRefs         []string `json:"evidence_refs,omitempty"`
	CognitiveKind        string   `json:"cognitive_kind,omitempty"`
	ConflictPolicy       string   `json:"conflict_policy,omitempty"`
	InstructionAuthority string   `json:"instruction_authority,omitempty"`
	ApprovalRef          string   `json:"approval_ref,omitempty"`
	ReasonCode           string   `json:"reason_code,omitempty"`
	DerivedImpactRefs    []string `json:"derived_impact_refs,omitempty"`
}

type ClaimLifecycleView struct {
	VersionRef        string   `json:"version_ref"`
	BranchID          string   `json:"branch_id"`
	ClaimKey          *string  `json:"claim_key,omitempty"`
	CognitiveKind     string   `json:"cognitive_kind"`
	LifecycleState    string   `json:"lifecycle_state"`
	ResolutionStatus  string   `json:"resolution_status"`
	EvidenceRefs      []string `json:"evidence_refs"`
	SupersededBy      *string  `json:"superseded_by,omitempty"`
	QuarantinedReason *string  `json:"quarantined_reason,omitempty"`
	ApprovalRef       *string  `json:"approval_ref,omitempty"`
	UpdatedAtEpoch    uint64   `json:"updated_at_epoch"`
	LastProposalID    string   `json:"last_proposal_id"`
}

type ConflictRecordView struct {
	ConflictID           string  `json:"conflict_id"`
	BranchID             string  `json:"branch_id"`
	ClaimKey             string  `json:"claim_key"`
	Kind                 string  `json:"kind"`
	ExistingVersionRef   string  `json:"existing_version_ref"`
	ContestingVersionRef string  `json:"contesting_version_ref"`
	ProposalID           string  `json:"proposal_id"`
	DetectedAtCommit     uint64  `json:"detected_at_commit"`
	DetectedAtEpoch      uint64  `json:"detected_at_epoch"`
	Resolved             bool    `json:"resolved"`
	ResolutionProposalID *string `json:"resolution_proposal_id,omitempty"`
}

type DerivedImpactView struct {
	RootVersionRef        string   `json:"root_version_ref"`
	CascadedVersionRefs   []string `json:"cascaded_version_refs"`
	AppliedLifecycleState string   `json:"applied_lifecycle_state"`
}

type ProposalOutcomeResponse struct {
	ContractVersion           string              `json:"contract_version"`
	ProposalID                string              `json:"proposal_id"`
	Kind                      string              `json:"kind"`
	Status                    string              `json:"status"`
	RevalidatedCommitSequence uint64              `json:"revalidated_commit_sequence"`
	LifecycleEpoch            uint64              `json:"lifecycle_epoch"`
	LifecycleRecord           *ClaimLifecycleView `json:"lifecycle_record,omitempty"`
	Conflict                  *ConflictRecordView `json:"conflict,omitempty"`
	Impact                    *DerivedImpactView  `json:"impact,omitempty"`
	RejectionReason           *string             `json:"rejection_reason,omitempty"`
}

type ProposalListResponse struct {
	ContractVersion string                    `json:"contract_version"`
	ScopeKey        string                    `json:"scope_key"`
	LifecycleEpoch  uint64                    `json:"lifecycle_epoch"`
	Proposals       []ProposalOutcomeResponse `json:"proposals"`
}

type ClaimsInspectionResponse struct {
	ContractVersion string               `json:"contract_version"`
	ScopeKey        string               `json:"scope_key"`
	BranchID        string               `json:"branch_id"`
	LifecycleEpoch  uint64               `json:"lifecycle_epoch"`
	Claims          []ClaimLifecycleView `json:"claims"`
	Conflicts       []ConflictRecordView `json:"conflicts"`
}

type BranchForkRequest struct {
	ScopeKey       string `json:"scope_key,omitempty"`
	Name           string `json:"name,omitempty"`
	ParentBranchID string `json:"parent_branch_id,omitempty"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

type BranchRecordView struct {
	BranchID           string  `json:"branch_id"`
	Name               string  `json:"name"`
	ParentBranchID     *string `json:"parent_branch_id,omitempty"`
	IsRoot             bool    `json:"is_root"`
	Status             string  `json:"status"`
	ForkCommitSequence *uint64 `json:"fork_commit_sequence,omitempty"`
	CreatedAt          string  `json:"created_at"`
	MergedAt           *string `json:"merged_at,omitempty"`
	DroppedAt          *string `json:"dropped_at,omitempty"`
}

type BranchListResponse struct {
	ContractVersion string             `json:"contract_version"`
	ScopeKey        string             `json:"scope_key"`
	RootBranchID    string             `json:"root_branch_id"`
	Branches        []BranchRecordView `json:"branches"`
}

type BranchDiffChangeView struct {
	VersionRef       string  `json:"version_ref"`
	ClaimKey         *string `json:"claim_key,omitempty"`
	LifecycleState   string  `json:"lifecycle_state"`
	ResolutionStatus string  `json:"resolution_status"`
	ChangeKind       string  `json:"change_kind"`
}

type BranchDiffResponse struct {
	ContractVersion     string                 `json:"contract_version"`
	ScopeKey            string                 `json:"scope_key"`
	BranchID            string                 `json:"branch_id"`
	ParentBranchID      string                 `json:"parent_branch_id"`
	ForkCommitSequence  uint64                 `json:"fork_commit_sequence"`
	EngineObjectChanges uint64                 `json:"engine_object_changes"`
	EngineEdgeChanges   uint64                 `json:"engine_edge_changes"`
	LifecycleChanges    []BranchDiffChangeView `json:"lifecycle_changes"`
	OpenConflicts       []ConflictRecordView   `json:"open_conflicts"`
}

type BranchMergeRequest struct {
	ScopeKey       string `json:"scope_key,omitempty"`
	ConflictPolicy string `json:"conflict_policy,omitempty"`
	ReasonCode     string `json:"reason_code,omitempty"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

type BranchMergeResponse struct {
	ContractVersion string               `json:"contract_version"`
	ScopeKey        string               `json:"scope_key"`
	BranchID        string               `json:"branch_id"`
	TargetBranchID  string               `json:"target_branch_id"`
	Status          string               `json:"status"`
	MergedProposals uint64               `json:"merged_proposals"`
	Conflicts       []ConflictRecordView `json:"conflicts"`
	LifecycleEpoch  uint64               `json:"lifecycle_epoch"`
}

type BranchDropResponse struct {
	ContractVersion string `json:"contract_version"`
	ScopeKey        string `json:"scope_key"`
	BranchID        string `json:"branch_id"`
	Status          string `json:"status"`
	DroppedAt       string `json:"dropped_at"`
}
