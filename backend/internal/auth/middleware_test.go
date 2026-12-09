package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubVerifier struct {
	user User
	err  error
	token string
}

func (s *stubVerifier) Verify(_ context.Context, token string) (User, error) {
	s.token = token
	return s.user, s.err
}

func TestMiddlewareRejectsMissingBearerToken(t *testing.T) {
	called := false
	handler := Middleware(&stubVerifier{}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/me", nil))

	if rec.Code != http.StatusUnauthorized || called {
		t.Fatalf("status=%d called=%v; want 401 and handler not called", rec.Code, called)
	}
}

func TestMiddlewareAddsAuthenticatedUserToContext(t *testing.T) {
	verifier := &stubVerifier{user: User{ID: "user-123", Email: "owner@example.com"}}
	handler := Middleware(verifier, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := UserFromContext(r.Context())
		if !ok || user.ID != "user-123" {
			t.Errorf("authenticated user missing from request context")
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	req.Header.Set("Authorization", "Bearer sample-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || verifier.token != "sample-token" {
		t.Fatalf("status=%d token=%q", rec.Code, verifier.token)
	}
}

func TestMiddlewareRejectsInvalidToken(t *testing.T) {
	handler := Middleware(&stubVerifier{err: errors.New("rejected")}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("protected handler must not run")
	}))
	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	req.Header.Set("Authorization", "Bearer expired")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d; want 401", rec.Code)
	}
}
