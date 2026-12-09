package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSupabaseVerifierSendsBearerAndAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/user" {
			t.Errorf("path=%q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer access-token" {
			t.Errorf("authorization header not forwarded correctly")
		}
		if r.Header.Get("apikey") != "public-key" {
			t.Errorf("apikey header not forwarded correctly")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"user-123","email":"owner@example.com"}`))
	}))
	defer server.Close()

	verifier, err := NewSupabaseVerifier(server.URL, "public-key")
	if err != nil {
		t.Fatal(err)
	}
	user, err := verifier.Verify(t.Context(), "access-token")
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != "user-123" || user.Email != "owner@example.com" {
		t.Fatalf("unexpected user: %#v", user)
	}
}

func TestSupabaseVerifierRejectsNonLocalHTTPURL(t *testing.T) {
	_, err := NewSupabaseVerifier("http://example.com", "public-key")
	if err == nil {
		t.Fatal("expected non-local HTTP URL to be rejected")
	}
}

func TestSupabaseVerifierRejectsRejectedToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	verifier, err := NewSupabaseVerifier(server.URL, "public-key")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifier.Verify(t.Context(), "expired-token"); err == nil {
		t.Fatal("expected rejected token to return an error")
	}
}
