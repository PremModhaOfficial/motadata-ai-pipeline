// Package domain provides tests for api-gateway domain types.
// [traces-to: api-gateway]
package domain

import (
	"encoding/json"
	"testing"
)

func TestRequestEnvelope_JSON(t *testing.T) {
	env := RequestEnvelope{
		Body:        []byte(`{"name":"test"}`),
		PathParams:  map[string]string{"id": "123"},
		QueryParams: map[string]string{"page": "1"},
	}

	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var got RequestEnvelope
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if string(got.Body) != `{"name":"test"}` {
		t.Errorf("Body = %s, want {\"name\":\"test\"}", got.Body)
	}
	if got.PathParams["id"] != "123" {
		t.Errorf("PathParams[id] = %s, want 123", got.PathParams["id"])
	}
	if got.QueryParams["page"] != "1" {
		t.Errorf("QueryParams[page] = %s, want 1", got.QueryParams["page"])
	}
}

func TestResponseEnvelope_SuccessJSON(t *testing.T) {
	env := ResponseEnvelope{
		Success: true,
		Data:    map[string]string{"id": "123"},
	}

	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var got ResponseEnvelope
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if !got.Success {
		t.Error("expected success=true")
	}
	if got.Error != nil {
		t.Error("expected nil error")
	}
}

func TestResponseEnvelope_ErrorJSON(t *testing.T) {
	env := ResponseEnvelope{
		Success: false,
		Error: &ErrorInfo{
			Code:    "NOT_FOUND",
			Message: "user not found",
		},
	}

	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var got ResponseEnvelope
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if got.Success {
		t.Error("expected success=false")
	}
	if got.Error == nil {
		t.Fatal("expected non-nil error")
	}
	if got.Error.Code != "NOT_FOUND" {
		t.Errorf("Error.Code = %s, want NOT_FOUND", got.Error.Code)
	}
}

func TestRequestEnvelope_EmptyFields(t *testing.T) {
	env := RequestEnvelope{}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	// With omitempty, empty fields should not appear
	if _, ok := got["body"]; ok {
		t.Error("expected body to be omitted when empty")
	}
}
