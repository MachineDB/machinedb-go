package machinedb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func loadGoldenFixture(t *testing.T, name string) []byte {
	t.Helper()
	candidates := []string{
		filepath.Join("..", "..", "contracts", "fixtures", name),
		filepath.Join("testdata", "fixtures", name),
	}
	for _, p := range candidates {
		if data, err := os.ReadFile(p); err == nil {
			return data
		}
	}
	t.Fatalf("golden fixture %q not found in %v", name, candidates)
	return nil
}

func TestGoldenWireFixturesAndReadPurpose(t *testing.T) {
	capsJSON := loadGoldenFixture(t, "capabilities-v1.json")
	ingestJSON := loadGoldenFixture(t, "episode-ingest-receipt-v1.json")
	statusJSON := loadGoldenFixture(t, "operation-status-response-v1.json")
	recallJSON := loadGoldenFixture(t, "recall-response-v1.json")
	purgeJSON := loadGoldenFixture(t, "mutation-receipt-purge-v1.json")
	proposalJSON := loadGoldenFixture(t, "v2-proposal-outcome.json")
	mergeJSON := loadGoldenFixture(t, "v2-branch-merge-response.json")

	var capturedRecallBody map[string]any
	var capturedRecallHeaders http.Header

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/capabilities":
			_, _ = w.Write(capsJSON)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/episodes":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write(ingestJSON)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/operations/01950000-0000-7000-8000-000000000002":
			_, _ = w.Write(statusJSON)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/recall":
			capturedRecallHeaders = r.Header.Clone()
			_ = json.NewDecoder(r.Body).Decode(&capturedRecallBody)
			_, _ = w.Write(recallJSON)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/mutations/purge":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write(purgeJSON)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/proposals":
			_, _ = w.Write(proposalJSON)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/branches/01950000-0000-7000-8000-000000000099/merge":
			_, _ = w.Write(mergeJSON)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "mdb_live_fixture_test_key_123456")
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	ctx := context.Background()

	// 1. Capabilities with degraded state
	caps, err := client.Capabilities(ctx)
	if err != nil {
		t.Fatalf("Capabilities failed: %v", err)
	}
	if len(caps.Capabilities) != 3 || caps.Capabilities[2].State != "degraded" {
		t.Fatalf("unexpected capabilities: %+v", caps.Capabilities)
	}

	// 2. EpisodeIngestReceipt decodes processing_state, accepted_at, and populates compat State
	ingest, err := client.IngestEpisode(ctx, EpisodeIngestRequest{
		ScopeKey:    "default",
		Actor:       "user",
		ContentType: "text",
		Content:     "Production deploy window moved to Thursday 14:00 UTC.",
		EventTime:   "2026-12-03T18:00:00Z",
		Source:      EpisodeSource{Kind: "chat"},
	}, "fixture-idem-1")
	if err != nil {
		t.Fatalf("IngestEpisode failed: %v", err)
	}
	if ingest.ProcessingState != "recall_ready" || ingest.State != "recall_ready" {
		t.Fatalf("expected processing_state/state=recall_ready, got %+v", ingest)
	}
	if ingest.AcceptedAt != "2026-12-03T18:00:00Z" {
		t.Fatalf("expected accepted_at to decode, got %q", ingest.AcceptedAt)
	}

	// 3. OperationStatusResponse decodes processing_state and compat State
	opStatus, err := client.OperationStatus(ctx, ingest.OperationID)
	if err != nil {
		t.Fatalf("OperationStatus failed: %v", err)
	}
	if opStatus.ProcessingState != "recall_ready" || opStatus.State != "recall_ready" {
		t.Fatalf("expected op processing_state/state=recall_ready, got %+v", opStatus)
	}

	// 4. RecallWithPurpose sends X-MachineDB-* headers, defaults include_provenance=true,
	//    and decodes BOTH text and JSON object content + source_refs!
	recall, err := client.RecallWithPurpose(
		ctx,
		RecallRequest{Query: "deploy window", ScopeKeys: []string{"default"}},
		&ReadPurposeOptions{
			ReadPurpose:       "assistant_reply",
			MaxClassification: "confidential",
			ReleaseMode:       "redacted_fields",
			MaxReleaseBytes:   4096,
			RedactFields:      []string{"email", "ssn"},
		},
	)
	if err != nil {
		t.Fatalf("RecallWithPurpose failed: %v", err)
	}
	if capturedRecallBody["include_provenance"] != true {
		t.Fatalf("expected default include_provenance=true, got %v", capturedRecallBody["include_provenance"])
	}
	if capturedRecallHeaders.Get("X-MachineDB-Read-Purpose") != "assistant_reply" ||
		capturedRecallHeaders.Get("X-MachineDB-Max-Classification") != "confidential" ||
		capturedRecallHeaders.Get("X-MachineDB-Release-Mode") != "redacted_fields" ||
		capturedRecallHeaders.Get("X-MachineDB-Max-Release-Bytes") != "4096" ||
		capturedRecallHeaders.Get("X-MachineDB-Redact-Fields") != "email,ssn" {
		t.Fatalf("missing read purpose headers: %+v", capturedRecallHeaders)
	}
	if len(recall.Segments) != 2 {
		t.Fatalf("expected 2 segments, got %d", len(recall.Segments))
	}
	if textContent, ok := recall.Segments[0].Content.(string); !ok || textContent == "" {
		t.Fatalf("expected string text content on segment 0, got %T %v", recall.Segments[0].Content, recall.Segments[0].Content)
	}
	jsonObj, ok := recall.Segments[1].Content.(map[string]any)
	if !ok || jsonObj["service"] != "billing-api" || jsonObj["approved"] != true {
		t.Fatalf("expected decoded JSON object content on segment 1, got %T %#v", recall.Segments[1].Content, recall.Segments[1].Content)
	}
	if recall.Segments[1].ContentType != "json" || recall.Segments[1].Classification != "confidential" {
		t.Fatalf("unexpected segment 1 metadata: %+v", recall.Segments[1])
	}
	if len(recall.Segments[1].SourceRefs) != 1 || recall.Segments[1].SourceRefs[0].SourceID != "01950000-0000-7000-8000-000000000009" {
		t.Fatalf("expected source_refs to decode, got %+v", recall.Segments[1].SourceRefs)
	}

	// Explicit IncludeProvenance=Bool(false) is respected
	if _, err := client.Recall(ctx, RecallRequest{
		Query:             "deploy window",
		ScopeKeys:         []string{"default"},
		IncludeProvenance: Bool(false),
	}); err != nil {
		t.Fatalf("Recall with Bool(false) failed: %v", err)
	}
	if capturedRecallBody["include_provenance"] != false {
		t.Fatalf("expected explicit include_provenance=false, got %v", capturedRecallBody["include_provenance"])
	}

	// 5. MutationReceipt decodes state + processing_state + hybrid pq_signature DeletionCertificateV1
	purge, err := client.Purge(ctx, MutationRequest{TargetRef: ingest.EpisodeID, ReasonCode: "gdpr_erasure"}, "fixture-purge-1")
	if err != nil {
		t.Fatalf("Purge failed: %v", err)
	}
	if purge.ProcessingState != "purged" || purge.State != "purged" {
		t.Fatalf("expected purged processing_state/state, got %+v", purge)
	}
	if purge.DeletionCertificate == nil || purge.DeletionCertificate.PQSignature["key_spec"] != "ML_DSA_87" {
		t.Fatalf("expected hybrid PQSignature ML_DSA_87, got %+v", purge.DeletionCertificate)
	}

	// 6. V2 proposal & branch merge fixtures decode cleanly
	prop, err := client.SubmitProposal(ctx, ProposalRequest{Kind: "assert", TargetRef: "x"}, "fixture-prop-1")
	if err != nil || prop.LifecycleRecord == nil || prop.LifecycleRecord.LifecycleState != "active" {
		t.Fatalf("SubmitProposal fixture decode failed: %v %+v", err, prop)
	}
	merged, err := client.MergeBranch(ctx, "01950000-0000-7000-8000-000000000099", BranchMergeRequest{
		IdempotencyKey: "fixture-merge-1",
	})
	if err != nil || merged.Status != "merged" || merged.MergedProposals != 2 {
		t.Fatalf("MergeBranch fixture decode failed: %v %+v", err, merged)
	}
}
