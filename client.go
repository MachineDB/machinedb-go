package machinedb

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ClientOption configures a MachineDB Client.
type ClientOption func(*Client)

// WithHTTPClient overrides the underlying *http.Client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithTimeout sets the timeout on the default http.Client.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		if timeout > 0 {
			c.httpClient.Timeout = timeout
		}
	}
}

// Client is a concurrency-safe HTTP client for MachineDB Agent Memory API v1 & v2.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a configured MachineDB client.
func NewClient(baseURL, apiKey string, opts ...ClientOption) (*Client, error) {
	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("machinedb: baseURL is required")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("machinedb: apiKey is required")
	}
	c := &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// --- v1 API ---

func (c *Client) Capabilities(ctx context.Context) (*CapabilitiesResponse, error) {
	var out CapabilitiesResponse
	if err := c.doJSON(ctx, http.MethodGet, "/v1/capabilities", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) IngestEpisode(ctx context.Context, req EpisodeIngestRequest, idempotencyKey string) (*EpisodeIngestReceipt, error) {
	if req.Metadata == nil {
		req.Metadata = map[string]string{}
	}
	var out EpisodeIngestReceipt
	headers := map[string]string{"Idempotency-Key": idempotencyKey}
	if err := c.doJSON(ctx, http.MethodPost, "/v1/episodes", req, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) OperationStatus(ctx context.Context, operationID string) (*OperationStatusResponse, error) {
	var out OperationStatusResponse
	path := "/v1/operations/" + url.PathEscape(operationID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Recall(ctx context.Context, req RecallRequest) (*RecallResponse, error) {
	return c.RecallWithPurpose(ctx, req, nil)
}

func (c *Client) RecallWithPurpose(ctx context.Context, req RecallRequest, purpose *ReadPurposeOptions) (*RecallResponse, error) {
	if req.MaxCandidates == 0 {
		req.MaxCandidates = 20
	}
	if req.MaxSegments == 0 {
		req.MaxSegments = 8
	}
	if req.MaxContextTokens == 0 {
		req.MaxContextTokens = 2048
	}
	if req.Consistency == "" {
		req.Consistency = "eventual"
	}
	if req.IncludeProvenance == nil {
		req.IncludeProvenance = Bool(true)
	}
	var headers map[string]string
	if purpose != nil {
		headers = map[string]string{}
		if purpose.ReadPurpose != "" {
			headers["X-MachineDB-Read-Purpose"] = purpose.ReadPurpose
		}
		if purpose.MaxClassification != "" {
			headers["X-MachineDB-Max-Classification"] = purpose.MaxClassification
		}
		if purpose.ReleaseMode != "" {
			headers["X-MachineDB-Release-Mode"] = purpose.ReleaseMode
		}
		if purpose.MaxReleaseBytes > 0 {
			headers["X-MachineDB-Max-Release-Bytes"] = strconv.Itoa(purpose.MaxReleaseBytes)
		}
		if len(purpose.RedactFields) > 0 {
			headers["X-MachineDB-Redact-Fields"] = strings.Join(purpose.RedactFields, ",")
		}
	}
	var out RecallResponse
	if err := c.doJSON(ctx, http.MethodPost, "/v1/recall", req, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Suppress(ctx context.Context, req MutationRequest, idempotencyKey string) (*MutationReceipt, error) {
	var out MutationReceipt
	headers := map[string]string{"Idempotency-Key": idempotencyKey}
	if err := c.doJSON(ctx, http.MethodPost, "/v1/mutations/suppress", req, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Invalidate(ctx context.Context, req MutationRequest, idempotencyKey string) (*MutationReceipt, error) {
	var out MutationReceipt
	headers := map[string]string{"Idempotency-Key": idempotencyKey}
	if err := c.doJSON(ctx, http.MethodPost, "/v1/mutations/invalidate", req, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Purge(ctx context.Context, req MutationRequest, idempotencyKey string) (*MutationReceipt, error) {
	var out MutationReceipt
	headers := map[string]string{"Idempotency-Key": idempotencyKey}
	if err := c.doJSON(ctx, http.MethodPost, "/v1/mutations/purge", req, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) PurgeStatus(ctx context.Context, operationID string) (*OperationStatusResponse, error) {
	var out OperationStatusResponse
	path := "/v1/purges/" + url.PathEscape(operationID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// --- v2 Explain API ---

func (c *Client) CapabilitiesV2(ctx context.Context) (*CapabilitiesV2Response, error) {
	var out CapabilitiesV2Response
	if err := c.doJSON(ctx, http.MethodGet, "/v2/capabilities", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ExplainV2(ctx context.Context, req ExplainV2Request) (ExplainV2Response, error) {
	if req.ContractVersion == "" {
		req.ContractVersion = "2.0.0"
	}
	if req.MaxRelated == 0 {
		req.MaxRelated = 16
	}
	if req.MaxOutputBytes == 0 {
		req.MaxOutputBytes = 65536
	}
	var out ExplainV2Response
	if err := c.doJSON(ctx, http.MethodPost, "/v2/explain", req, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// --- v2 M3 Proposals & Claim Lifecycle ---

func (c *Client) SubmitProposal(ctx context.Context, req ProposalRequest, idempotencyKey string) (*ProposalOutcomeResponse, error) {
	var headers map[string]string
	if idempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": idempotencyKey}
	}
	var out ProposalOutcomeResponse
	if err := c.doJSON(ctx, http.MethodPost, "/v2/proposals", req, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListProposals(ctx context.Context, scopeKey string) (*ProposalListResponse, error) {
	var out ProposalListResponse
	path := withQuery("/v2/proposals", map[string]string{"scope_key": scopeKey})
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) InspectClaims(ctx context.Context, scopeKey, branchID string) (*ClaimsInspectionResponse, error) {
	var out ClaimsInspectionResponse
	path := withQuery("/v2/claims", map[string]string{
		"scope_key": scopeKey,
		"branch_id": branchID,
	})
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) MutateClaimLifecycle(ctx context.Context, req ProposalRequest, idempotencyKey string) (*ProposalOutcomeResponse, error) {
	var headers map[string]string
	if idempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": idempotencyKey}
	}
	var out ProposalOutcomeResponse
	if err := c.doJSON(ctx, http.MethodPost, "/v2/claims/lifecycle", req, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// --- v2 M3 Branches ---

func (c *Client) ForkBranch(ctx context.Context, req BranchForkRequest, idempotencyKey string) (*BranchRecordView, error) {
	var headers map[string]string
	if idempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": idempotencyKey}
	}
	var out BranchRecordView
	if err := c.doJSON(ctx, http.MethodPost, "/v2/branches", req, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListBranches(ctx context.Context, scopeKey string) (*BranchListResponse, error) {
	var out BranchListResponse
	path := withQuery("/v2/branches", map[string]string{"scope_key": scopeKey})
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DiffBranch(ctx context.Context, branchID, scopeKey string) (*BranchDiffResponse, error) {
	var out BranchDiffResponse
	path := withQuery("/v2/branches/"+url.PathEscape(branchID)+"/diff", map[string]string{"scope_key": scopeKey})
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) MergeBranch(ctx context.Context, branchID string, req BranchMergeRequest) (*BranchMergeResponse, error) {
	var out BranchMergeResponse
	path := "/v2/branches/" + url.PathEscape(branchID) + "/merge"
	var headers map[string]string
	if req.IdempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": req.IdempotencyKey}
	}
	if err := c.doJSON(ctx, http.MethodPost, path, req, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DropBranch(ctx context.Context, branchID, scopeKey string) (*BranchDropResponse, error) {
	return c.DropBranchWithIdempotency(ctx, branchID, scopeKey, "")
}

func (c *Client) DropBranchWithIdempotency(ctx context.Context, branchID, scopeKey, idempotencyKey string) (*BranchDropResponse, error) {
	var out BranchDropResponse
	path := withQuery("/v2/branches/"+url.PathEscape(branchID), map[string]string{"scope_key": scopeKey})
	var headers map[string]string
	if idempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": idempotencyKey}
	}
	if err := c.doJSON(ctx, http.MethodDelete, path, nil, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) doJSON(
	ctx context.Context,
	method string,
	path string,
	payload any,
	extraHeaders map[string]string,
	out any,
) error {
	var bodyReader io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("machinedb: encode request: %w", err)
		}
		bodyReader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("machinedb: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("machinedb: request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
	if err != nil {
		return fmt.Errorf("machinedb: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var env APIErrorEnvelope
		_ = json.Unmarshal(raw, &env)
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			Code:       fmt.Sprintf("http_%d", resp.StatusCode),
			Message:    strings.TrimSpace(string(raw)),
			Retryable:  resp.StatusCode >= 500,
		}
		if env.Error != nil {
			if env.Error.Code != "" {
				apiErr.Code = env.Error.Code
			}
			if env.Error.Message != "" {
				apiErr.Message = env.Error.Message
			}
			apiErr.RequestID = env.Error.RequestID
			apiErr.Retryable = env.Error.Retryable
			apiErr.Details = env.Error.Details
		}
		return apiErr
	}

	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("machinedb: decode response: %w", err)
		}
	}
	return nil
}

func withQuery(path string, params map[string]string) string {
	values := url.Values{}
	for k, v := range params {
		if v != "" {
			values.Set(k, v)
		}
	}
	encoded := values.Encode()
	if encoded == "" {
		return path
	}
	return path + "?" + encoded
}
