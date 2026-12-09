package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// User is the authenticated Supabase user identity used by the API.
type User struct {
	ID    string `json:"id"`
	Email string `json:"email,omitempty"`
}

type contextKey struct{}

// UserFromContext returns the authenticated user attached by Middleware.
func UserFromContext(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(contextKey{}).(User)
	return user, ok
}

// Verifier validates an access token and returns its authenticated user.
type Verifier interface {
	Verify(ctx context.Context, accessToken string) (User, error)
}

// SupabaseVerifier validates access tokens using Supabase Auth's user endpoint.
type SupabaseVerifier struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewSupabaseVerifier(projectURL, apiKey string) (*SupabaseVerifier, error) {
	projectURL = strings.TrimRight(strings.TrimSpace(projectURL), "/")
	apiKey = strings.TrimSpace(apiKey)
	if projectURL == "" || apiKey == "" {
		return nil, errors.New("Supabase URL and API key are required")
	}

	parsed, err := url.Parse(projectURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return nil, errors.New("Supabase URL must be an absolute HTTP(S) URL")
	}
	if parsed.Scheme != "https" && parsed.Hostname() != "localhost" && parsed.Hostname() != "127.0.0.1" {
		return nil, errors.New("Supabase URL must use HTTPS outside localhost")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("Supabase URL must not contain credentials, query, or fragment")
	}

	return &SupabaseVerifier{
		baseURL: projectURL,
		apiKey:  apiKey,
		client:  &http.Client{Timeout: 8 * time.Second},
	}, nil
}

func (v *SupabaseVerifier) Verify(ctx context.Context, accessToken string) (User, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" || strings.ContainsAny(accessToken, "\r\n") {
		return User{}, errors.New("invalid access token")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.baseURL+"/auth/v1/user", nil)
	if err != nil {
		return User{}, fmt.Errorf("create Supabase auth request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("apikey", v.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := v.client.Do(req)
	if err != nil {
		return User{}, fmt.Errorf("verify access token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		return User{}, errors.New("access token was rejected")
	}

	var user User
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&user); err != nil {
		return User{}, errors.New("invalid response from Supabase Auth")
	}
	if strings.TrimSpace(user.ID) == "" {
		return User{}, errors.New("Supabase Auth returned no user ID")
	}
	return user, nil
}
