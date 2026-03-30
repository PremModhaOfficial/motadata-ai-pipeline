// Package domain contains domain types for the api-gateway.
// [traces-to: api-gateway]
package domain

// RequestEnvelope is the standardized payload sent to backend services via NATS.
// The generic proxy in adapters/http/proxy.go constructs this.
type RequestEnvelope struct {
	Body        []byte            `json:"body,omitempty"`
	PathParams  map[string]string `json:"path_params,omitempty"`
	QueryParams map[string]string `json:"query_params,omitempty"`
}

// ResponseEnvelope is the standardized response from backend services.
type ResponseEnvelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo contains error details in the response envelope.
type ErrorInfo struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}
