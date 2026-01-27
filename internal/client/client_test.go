// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func mustEncode(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Fatalf("failed to encode response: %s", err)
	}
}

func TestNew_RequiresEndpoint(t *testing.T) {
	_, err := New(Config{Token: "tok"})
	if err == nil {
		t.Fatal("expected error for missing endpoint")
	}
}

func TestNew_RequiresToken(t *testing.T) {
	_, err := New(Config{Endpoint: "https://example.com"})
	if err == nil {
		t.Fatal("expected error for missing token")
	}
}

func TestNew_RequiresScheme(t *testing.T) {
	_, err := New(Config{Endpoint: "example.com", Token: "tok"})
	if err == nil {
		t.Fatal("expected error for missing scheme")
	}
}

func TestNew_Success(t *testing.T) {
	c, err := New(Config{Endpoint: "https://example.com", Token: "tok"})
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}

func TestBuildURL(t *testing.T) {
	c, _ := New(Config{Endpoint: "https://example.com/admin", Token: "tok"})

	got := c.buildURL("/v2/GetKeyInfo", nil)
	want := "https://example.com/admin/v2/GetKeyInfo"
	if got != want {
		t.Errorf("buildURL() = %s, want %s", got, want)
	}
}

func TestBuildURL_TrailingSlash(t *testing.T) {
	c, _ := New(Config{Endpoint: "https://example.com/admin/", Token: "tok"})

	got := c.buildURL("/v2/Test", nil)
	want := "https://example.com/admin/v2/Test"
	if got != want {
		t.Errorf("buildURL() = %s, want %s", got, want)
	}
}

func TestDoJSON_AuthHeader(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		mustEncode(t, w, map[string]string{})
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, Token: "test-token"})
	var out map[string]string
	_ = c.doJSON(context.Background(), http.MethodGet, "/test", nil, nil, &out)

	want := "Bearer test-token"
	if gotAuth != want {
		t.Errorf("Authorization header = %q, want %q", gotAuth, want)
	}
}

func TestDoJSON_UserAgent(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusOK)
		mustEncode(t, w, map[string]string{})
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, Token: "tok", UserAgent: "test-agent/1.0"})
	var out map[string]string
	_ = c.doJSON(context.Background(), http.MethodGet, "/test", nil, nil, &out)

	if gotUA != "test-agent/1.0" {
		t.Errorf("User-Agent = %q, want %q", gotUA, "test-agent/1.0")
	}
}

func TestDoJSON_ErrorResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		if _, err := w.Write([]byte("not found")); err != nil {
			t.Errorf("failed to write response: %s", err)
		}
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, Token: "tok"})
	err := c.doJSON(context.Background(), http.MethodGet, "/v2/Test", nil, nil, nil)
	if err == nil {
		t.Fatal("expected error for 404 response")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
	if apiErr.Method != http.MethodGet {
		t.Errorf("Method = %q, want %q", apiErr.Method, http.MethodGet)
	}
	if apiErr.Path != "/v2/Test" {
		t.Errorf("Path = %q, want %q", apiErr.Path, "/v2/Test")
	}
	if apiErr.Body != "not found" {
		t.Errorf("Body = %q, want %q", apiErr.Body, "not found")
	}
}

func TestDoJSON_PostBody(t *testing.T) {
	var gotBody map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("expected Content-Type: application/json")
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("failed to decode request body: %s", err)
		}
		w.WriteHeader(http.StatusOK)
		mustEncode(t, w, KeyInfo{AccessKeyID: "key1"})
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, Token: "tok"})
	payload := CreateKeyRequest{Name: "mykey"}
	var resp KeyInfo
	err := c.doJSON(context.Background(), http.MethodPost, "/v2/CreateKey", nil, payload, &resp)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if resp.AccessKeyID != "key1" {
		t.Errorf("AccessKeyID = %q, want %q", resp.AccessKeyID, "key1")
	}
}

func TestUpdateKeyRequest_MarshalJSON(t *testing.T) {
	req := UpdateKeyRequest{
		Name:       json.RawMessage("null"),
		Expiration: json.RawMessage(`"2025-01-01T00:00:00Z"`),
	}
	payload, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	var got map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatalf("failed to decode payload: %s", err)
	}
	if _, ok := got["name"]; !ok {
		t.Fatal("expected name to be present")
	}
	if got["name"] != nil {
		t.Fatalf("expected name to be null, got %v", got["name"])
	}
	if got["expiration"] != "2025-01-01T00:00:00Z" {
		t.Fatalf("expected expiration string, got %v", got["expiration"])
	}

	emptyPayload, err := json.Marshal(UpdateKeyRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if string(emptyPayload) != "{}" {
		t.Fatalf("expected empty payload {}, got %s", string(emptyPayload))
	}
}

func TestGetKeyInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Query().Get("id") != "key123" {
			t.Errorf("id query = %q, want %q", r.URL.Query().Get("id"), "key123")
		}
		mustEncode(t, w, KeyInfo{
			AccessKeyID: "key123",
			Name:        "test",
		})
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, Token: "tok"})
	info, err := c.GetKeyInfo(context.Background(), "key123", "", false)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if info.AccessKeyID != "key123" {
		t.Errorf("AccessKeyID = %q, want %q", info.AccessKeyID, "key123")
	}
}

func TestGetBucketInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		mustEncode(t, w, BucketInfo{
			ID:      "bucket1",
			Created: "2025-01-01T00:00:00Z",
		})
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, Token: "tok"})
	info, err := c.GetBucketInfo(context.Background(), "bucket1", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if info.ID != "bucket1" {
		t.Errorf("ID = %q, want %q", info.ID, "bucket1")
	}
}

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  APIError
		want string
	}{
		{
			name: "with method and path",
			err:  APIError{Method: "POST", Path: "/v2/CreateBucket", StatusCode: 500, Body: "internal error"},
			want: "garage API POST /v2/CreateBucket returned status 500: internal error",
		},
		{
			name: "without body",
			err:  APIError{Method: "GET", Path: "/v2/GetKeyInfo", StatusCode: 404},
			want: "garage API GET /v2/GetKeyInfo returned status 404",
		},
		{
			name: "without method",
			err:  APIError{StatusCode: 500, Body: "error"},
			want: "garage API returned status 500: error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			if got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDeleteKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Query().Get("id") != "key123" {
			t.Errorf("id query = %q, want %q", r.URL.Query().Get("id"), "key123")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, _ := New(Config{Endpoint: srv.URL, Token: "tok"})
	err := c.DeleteKey(context.Background(), "key123")
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
}
