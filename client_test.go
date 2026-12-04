package machinedb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientV1AndV2Endpoints(t *testing.T) {
	const token = "mdb_live_go_sdk_test_token_123456"
	var sawIdempotencyKey string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"contract_version": "1.0.0",
				"error": map[string]any{
					"code":      "unauthenticated",
					"message":   "invalid bearer token",
					"retryable": false,
				},
			})
			return
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/capabilities":
			_ = json.NewEncoder(w).Encode(CapabilitiesResponse{ContractVersion: "1.0.0", TenantIsolation: "single_tenant_instance"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/episodes":
			sawIdempotencyKey = r.Header.Get("Idempotency-Key")
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(EpisodeIngestReceipt{
				ContractVersion:  "1.0.0",
				EpisodeID:        "01950000-0000-7000-8000-000000000001",
				OperationID:      "01950000-0000-7000-8000-000000000002",
				State:            "recall_ready",
				ConsistencyToken: "ctok-1",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/operations/01950000-0000-7000-8000-000000000002":
			_ = json.NewEncoder(w).Encode(OperationStatusResponse{
				ContractVersion: "1.0.0",
				OperationID:     "01950000-0000-7000-8000-000000000002",
				State:           "recall_ready",
				UpdatedAt:       "2026-12-03T12:00:00Z",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/recall":
			_ = json.NewEncoder(w).Encode(RecallResponse{
				ContractVersion: "1.0.0",
				RecallID:        "01950000-0000-7000-8000-000000000003",
				Consistency:     "read_after_write",
				SourceCutToken:  "ctok-1",
				Segments:        []RecallSegment{{SegmentID: "seg-1", Boundary: "data", ScopeKey: "default", Content: "canary"}},
				Timing:          RecallTiming{TotalMS: 1},
			})
		case r.Method == http.MethodPost && (r.URL.Path == "/v1/mutations/suppress" || r.URL.Path == "/v1/mutations/invalidate" || r.URL.Path == "/v1/mutations/purge"):
			w.WriteHeader(http.StatusAccepted)
			state := "recall_ready"
			var cert *DeletionCertificateV1
			if r.URL.Path == "/v1/mutations/purge" {
				state = "purged"
				cert = &DeletionCertificateV1{
					CertificateVersion:      "1.0.0",
					DeletionID:              "del-1",
					TargetRef:               "01950000-0000-7000-8000-000000000001",
					ReasonCode:              "gdpr_erasure",
					CommitSequence:          5,
					DeletionLedgerWatermark: 1,
				}
			}
			_ = json.NewEncoder(w).Encode(MutationReceipt{
				ContractVersion:     "1.0.0",
				OperationID:         "01950000-0000-7000-8000-000000000004",
				State:               state,
				ConsistencyToken:    "ctok-2",
				DeletionCertificate: cert,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v2/capabilities":
			_ = json.NewEncoder(w).Encode(CapabilitiesV2Response{ContractVersion: "2.0.0", Profile: "local-opt-in-readonly-v2"})
		case r.Method == http.MethodPost && r.URL.Path == "/v2/explain":
			_ = json.NewEncoder(w).Encode(map[string]any{"contract_version": "2.0.0", "target": map[string]any{"id": "ep-1"}})
		case r.Method == http.MethodPost && (r.URL.Path == "/v2/proposals" || r.URL.Path == "/v2/claims/lifecycle"):
			_ = json.NewEncoder(w).Encode(ProposalOutcomeResponse{
				ContractVersion:           "2.0.0",
				ProposalID:                "01950000-0000-7000-8000-000000000010",
				Kind:                      "assert",
				Status:                    "committed",
				RevalidatedCommitSequence: 6,
				LifecycleEpoch:            2,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v2/proposals":
			_ = json.NewEncoder(w).Encode(ProposalListResponse{ContractVersion: "2.0.0", ScopeKey: "default", LifecycleEpoch: 2})
		case r.Method == http.MethodGet && r.URL.Path == "/v2/claims":
			_ = json.NewEncoder(w).Encode(ClaimsInspectionResponse{ContractVersion: "2.0.0", ScopeKey: "default", BranchID: "main", LifecycleEpoch: 2})
		case r.Method == http.MethodPost && r.URL.Path == "/v2/branches":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(BranchRecordView{
				BranchID:  "01950000-0000-7000-8000-000000000099",
				Name:      "exp-go",
				Status:    "active",
				CreatedAt: "2026-12-03T12:02:00Z",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v2/branches":
			_ = json.NewEncoder(w).Encode(BranchListResponse{ContractVersion: "2.0.0", ScopeKey: "default", RootBranchID: "main"})
		case r.Method == http.MethodGet && r.URL.Path == "/v2/branches/01950000-0000-7000-8000-000000000099/diff":
			_ = json.NewEncoder(w).Encode(BranchDiffResponse{
				ContractVersion:     "2.0.0",
				ScopeKey:            "default",
				BranchID:            "01950000-0000-7000-8000-000000000099",
				ParentBranchID:      "main",
				EngineObjectChanges: 2,
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v2/branches/01950000-0000-7000-8000-000000000099/merge":
			_ = json.NewEncoder(w).Encode(BranchMergeResponse{
				ContractVersion: "2.0.0",
				ScopeKey:        "default",
				BranchID:        "01950000-0000-7000-8000-000000000099",
				TargetBranchID:  "main",
				Status:          "merged",
				MergedProposals: 1,
				LifecycleEpoch:  3,
			})
		case r.Method == http.MethodDelete && r.URL.Path == "/v2/branches/01950000-0000-7000-8000-000000000099":
			_ = json.NewEncoder(w).Encode(BranchDropResponse{
				ContractVersion: "2.0.0",
				ScopeKey:        "default",
				BranchID:        "01950000-0000-7000-8000-000000000099",
				Status:          "dropped",
				DroppedAt:       "2026-12-03T12:03:00Z",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": "not_found"}})
		}
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, token)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	ctx := context.Background()

	if caps, err := client.Capabilities(ctx); err != nil || caps.ContractVersion != "1.0.0" {
		t.Fatalf("Capabilities failed: %v %+v", err, caps)
	}
	ingest, err := client.IngestEpisode(ctx, EpisodeIngestRequest{
		ScopeKey:    "default",
		Actor:       "user",
		ContentType: "text",
		Content:     "canary",
		EventTime:   "2026-12-03T12:00:00Z",
		Source:      EpisodeSource{Kind: "chat"},
	}, "go-idem-1")
	if err != nil || sawIdempotencyKey != "go-idem-1" {
		t.Fatalf("IngestEpisode failed: err=%v idem=%s", err, sawIdempotencyKey)
	}
	if status, err := client.OperationStatus(ctx, ingest.OperationID); err != nil || status.State != "recall_ready" {
		t.Fatalf("OperationStatus failed: %v %+v", err, status)
	}
	if recall, err := client.Recall(ctx, RecallRequest{Query: "canary", ScopeKeys: []string{"default"}}); err != nil || len(recall.Segments) != 1 {
		t.Fatalf("Recall failed: %v %+v", err, recall)
	}
	if sup, err := client.Suppress(ctx, MutationRequest{TargetRef: ingest.EpisodeID, ReasonCode: "hide"}, "go-sup-1"); err != nil || sup.State != "recall_ready" {
		t.Fatalf("Suppress failed: %v %+v", err, sup)
	}
	if inv, err := client.Invalidate(ctx, MutationRequest{TargetRef: ingest.EpisodeID, ReasonCode: "stale"}, "go-inv-1"); err != nil || inv.State != "recall_ready" {
		t.Fatalf("Invalidate failed: %v %+v", err, inv)
	}
	if purge, err := client.Purge(ctx, MutationRequest{TargetRef: ingest.EpisodeID, ReasonCode: "gdpr_erasure"}, "go-purge-1"); err != nil || purge.DeletionCertificate == nil || purge.DeletionCertificate.DeletionLedgerWatermark != 1 {
		t.Fatalf("Purge failed: %v %+v", err, purge)
	}
	if capsV2, err := client.CapabilitiesV2(ctx); err != nil || capsV2.ContractVersion != "2.0.0" {
		t.Fatalf("CapabilitiesV2 failed: %v %+v", err, capsV2)
	}
	if exp, err := client.ExplainV2(ctx, ExplainV2Request{
		Target:     ExplainV2Target{Kind: "episode", ID: ingest.EpisodeID},
		VersionRef: "ver-go-1",
	}); err != nil || exp["contract_version"] != "2.0.0" {
		t.Fatalf("ExplainV2 failed: %v %+v", err, exp)
	}
	if prop, err := client.SubmitProposal(ctx, ProposalRequest{Kind: "assert", ClaimKey: "deploy.region", TargetRef: "claim-1", EvidenceRefs: []string{ingest.EpisodeID}}, "go-prop-1"); err != nil || prop.Status != "committed" {
		t.Fatalf("SubmitProposal failed: %v %+v", err, prop)
	}
	if props, err := client.ListProposals(ctx, "default"); err != nil || props.LifecycleEpoch != 2 {
		t.Fatalf("ListProposals failed: %v %+v", err, props)
	}
	if claims, err := client.InspectClaims(ctx, "default", "main"); err != nil || claims.BranchID != "main" {
		t.Fatalf("InspectClaims failed: %v %+v", err, claims)
	}
	if lc, err := client.MutateClaimLifecycle(ctx, ProposalRequest{Kind: "retract", TargetRef: "claim-1"}, "go-lc-1"); err != nil || lc.Status != "committed" {
		t.Fatalf("MutateClaimLifecycle failed: %v %+v", err, lc)
	}
	branch, err := client.ForkBranch(ctx, BranchForkRequest{Name: "exp-go"}, "go-fork-1")
	if err != nil || branch.Status != "active" {
		t.Fatalf("ForkBranch failed: %v %+v", err, branch)
	}
	if branches, err := client.ListBranches(ctx, "default"); err != nil || branches.RootBranchID != "main" {
		t.Fatalf("ListBranches failed: %v %+v", err, branches)
	}
	if diff, err := client.DiffBranch(ctx, branch.BranchID, "default"); err != nil || diff.EngineObjectChanges != 2 {
		t.Fatalf("DiffBranch failed: %v %+v", err, diff)
	}
	if merged, err := client.MergeBranch(ctx, branch.BranchID, BranchMergeRequest{ConflictPolicy: "require_explicit_resolution"}); err != nil || merged.Status != "merged" {
		t.Fatalf("MergeBranch failed: %v %+v", err, merged)
	}
	if dropped, err := client.DropBranch(ctx, branch.BranchID, "default"); err != nil || dropped.Status != "dropped" {
		t.Fatalf("DropBranch failed: %v %+v", err, dropped)
	}

	// Verify structured APIError on 401
	badClient, _ := NewClient(srv.URL, "wrong-token")
	_, err = badClient.Capabilities(ctx)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 401 || apiErr.Code != "unauthenticated" {
		t.Fatalf("expected 401 APIError, got: %v", err)
	}
}
