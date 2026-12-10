package inventory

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

// Device is the owner-scoped inventory representation returned to the operator dashboard.
type Device struct {
	ID          string     `json:"id"`
	Name        string     `json:"device_name"`
	Platform    string     `json:"platform"`
	AgentVersion string    `json:"agent_version,omitempty"`
	Status      string     `json:"status"`
	EnrolledAt  *time.Time `json:"enrolled_at,omitempty"`
	LastSeenAt  *time.Time `json:"last_seen_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Store struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewStore(projectURL, serviceKey string) (*Store, error) {
	projectURL = strings.TrimRight(strings.TrimSpace(projectURL), "/")
	serviceKey = strings.TrimSpace(serviceKey)
	if projectURL == "" || serviceKey == "" {
		return nil, errors.New("Supabase URL and server service key are required")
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
	return &Store{baseURL: projectURL, apiKey: serviceKey, client: &http.Client{Timeout: 8 * time.Second}}, nil
}

// ListDevices always filters by the authenticated owner ID. The service key is only used server-side.
func (s *Store) ListDevices(ctx context.Context, ownerID string) ([]Device, error) {
	ownerID = strings.TrimSpace(ownerID)
	if ownerID == "" {
		return nil, errors.New("owner ID is required")
	}
	q := url.Values{}
	q.Set("select", "id,device_name,platform,agent_version,status,enrolled_at,last_seen_at,created_at")
	q.Set("user_id", "eq."+ownerID)
	q.Set("order", "created_at.desc")
	q.Set("limit", "200")
	endpoint := s.baseURL + "/rest/v1/devices?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil { return nil, fmt.Errorf("create inventory request: %w", err) }
	req.Header.Set("apikey", s.apiKey)
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Accept", "application/json")
	resp, err := s.client.Do(req)
	if err != nil { return nil, fmt.Errorf("query device inventory: %w", err) }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		return nil, fmt.Errorf("Supabase inventory query returned HTTP %d", resp.StatusCode)
	}
	var devices []Device
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&devices); err != nil {
		return nil, errors.New("invalid device inventory response")
	}
	if devices == nil { devices = []Device{} }
	return devices, nil
}
