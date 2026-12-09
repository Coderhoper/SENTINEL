package pairing

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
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

type Service struct { baseURL, serviceKey string; client *http.Client }
type StartInput struct { DeviceName string `json:"device_name"`; Platform string `json:"platform"`; PublicKey string `json:"public_key"` }
type StartResult struct { SessionID string `json:"session_id"`; PairingCode string `json:"pairing_code"`; PollSecret string `json:"poll_secret"`; ExpiresAt time.Time `json:"expires_at"` }
type ClaimResult struct { Status string `json:"status"`; DeviceID string `json:"device_id,omitempty"`; DeviceName string `json:"device_name,omitempty"`; Platform string `json:"platform,omitempty"`; PublicKey string `json:"public_key,omitempty"` }

func NewService(projectURL, serviceKey string) (*Service, error) {
	projectURL = strings.TrimRight(strings.TrimSpace(projectURL), "/")
	serviceKey = strings.TrimSpace(serviceKey)
	u, err := url.Parse(projectURL)
	if err != nil || u.Host == "" || u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")) {
		return nil, errors.New("Supabase URL must use HTTPS outside localhost")
	}
	if serviceKey == "" { return nil, errors.New("Supabase service role key is required") }
	return &Service{baseURL: projectURL, serviceKey: serviceKey, client: &http.Client{Timeout: 8*time.Second}}, nil
}

func (s *Service) Start(ctx context.Context, in StartInput) (StartResult, error) {
	in.DeviceName = strings.TrimSpace(in.DeviceName)
	if len(in.DeviceName) < 1 || len(in.DeviceName) > 100 { return StartResult{}, errors.New("device_name must be 1-100 characters") }
	if in.Platform != "windows" && in.Platform != "ubuntu" { return StartResult{}, errors.New("platform must be windows or ubuntu") }
	pub, err := base64.StdEncoding.DecodeString(in.PublicKey)
	if err != nil || len(pub) != ed25519.PublicKeySize { return StartResult{}, errors.New("public_key must be a base64-encoded Ed25519 public key") }

	codeBytes := make([]byte, 4)
	if _, err := rand.Read(codeBytes); err != nil { return StartResult{}, err }
	code := strconv.Itoa(100000 + int(codeBytes[0])<<8%900000) // overwritten below with unbiased range
	n := int(codeBytes[0])<<24 | int(codeBytes[1])<<16 | int(codeBytes[2])<<8 | int(codeBytes[3])
	code = fmt.Sprintf("%06d", n%1000000)
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil { return StartResult{}, err }
	secret := base64.RawURLEncoding.EncodeToString(secretBytes)
	expires := time.Now().UTC().Add(5*time.Minute)
	payload := map[string]any{"device_name":in.DeviceName,"platform":in.Platform,"public_key":in.PublicKey,"pairing_code_hash":hash(code),"poll_secret_hash":hash(secret),"expires_at":expires.Format(time.RFC3339Nano)}
	var rows []struct{ ID string `json:"id"` }
	if err := s.request(ctx, http.MethodPost, "/rest/v1/pairing_sessions?select=id", payload, &rows); err != nil { return StartResult{}, err }
	if len(rows) != 1 || rows[0].ID == "" { return StartResult{}, errors.New("pairing session was not created") }
	return StartResult{SessionID:rows[0].ID,PairingCode:code,PollSecret:secret,ExpiresAt:expires}, nil
}

func (s *Service) Approve(ctx context.Context, sessionID, code, userID string) (map[string]any, error) {
	if !validUUID(sessionID) || len(code)!=6 { return nil, errors.New("invalid pairing session or code") }
	var result map[string]any
	err := s.request(ctx,http.MethodPost,"/rest/v1/rpc/approve_pairing_session",map[string]any{"p_session_id":sessionID,"p_code_hash":hash(code),"p_user_id":userID},&result)
	if err != nil { return nil, err }
	return result,nil
}

func (s *Service) Claim(ctx context.Context, sessionID, secret string) (ClaimResult,error) {
	if !validUUID(sessionID) || len(secret)<32 { return ClaimResult{}, errors.New("invalid pairing credentials") }
	var result ClaimResult
	err:=s.request(ctx,http.MethodPost,"/rest/v1/rpc/claim_pairing_session",map[string]any{"p_session_id":sessionID,"p_poll_secret_hash":hash(secret)},&result)
	return result,err
}

func (s *Service) request(ctx context.Context, method, path string, body any, out any) error {
	data,err:=json.Marshal(body); if err!=nil{return err}
	req,err:=http.NewRequestWithContext(ctx,method,s.baseURL+path,bytes.NewReader(data)); if err!=nil{return err}
	req.Header.Set("apikey",s.serviceKey); req.Header.Set("Authorization","Bearer "+s.serviceKey); req.Header.Set("Content-Type","application/json"); req.Header.Set("Accept","application/json")
	if method==http.MethodPost && strings.Contains(path,"/rest/v1/pairing_sessions?") { req.Header.Set("Prefer","return=representation") }
	resp,err:=s.client.Do(req); if err!=nil{return err}; defer resp.Body.Close()
	raw,err:=io.ReadAll(io.LimitReader(resp.Body,1<<20)); if err!=nil{return err}
	if resp.StatusCode<200 || resp.StatusCode>=300 { return fmt.Errorf("pairing database request failed (%d)",resp.StatusCode) }
	if out!=nil && len(raw)>0 { if err:=json.Unmarshal(raw,out); err!=nil{return errors.New("invalid pairing database response")} }
	return nil
}
func hash(v string) string { sum:=sha256.Sum256([]byte(v)); return hex.EncodeToString(sum[:]) }
func validUUID(v string) bool { if len(v)!=36{return false}; _,err:=hex.DecodeString(strings.ReplaceAll(v,"-","")); return err==nil }
