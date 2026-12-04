package machinedb

import "fmt"

// APIErrorBody mirrors the closed MachineDB error envelope.
type APIErrorBody struct {
	Code      string         `json:"code"`
	Message   string         `json:"message,omitempty"`
	RequestID string         `json:"request_id,omitempty"`
	Retryable bool           `json:"retryable,omitempty"`
	Details   map[string]any `json:"details,omitempty"`
}

// APIErrorEnvelope wraps an error response from MachineDB.
type APIErrorEnvelope struct {
	ContractVersion string        `json:"contract_version,omitempty"`
	Error           *APIErrorBody `json:"error,omitempty"`
}

// APIError is returned whenever the server replies with a non-2xx status code.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	RequestID  string
	Retryable  bool
	Details    map[string]any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("machinedb api error (%d %s): %s", e.StatusCode, e.Code, e.Message)
}
