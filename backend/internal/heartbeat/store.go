package heartbeat

import (
    "bytes"
    "context"
    "crypto/ed25519"
    "encoding/base64"
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "net/http"
    "net/url"
    "strings"
    "time"
)

type Store struct { baseURL, key string; client *http.Client }
type deviceRow struct { PublicKey string `json:"public_key"`; Status string `json:"status"` }

func NewStore(projectURL, serviceKey string) (*Store, error) {
    projectURL = strings.TrimRight(strings.TrimSpace(projectURL), "/")
    serviceKey = strings.TrimSpace(serviceKey)
    u, err := url.Parse(projectURL)
    if err != nil || u.Host == "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) || serviceKey == "" {
        return nil, errors.New("valid Supabase URL and server service key are required")
    }
    return &Store{baseURL: projectURL, key: serviceKey, client: &http.Client{Timeout: 8*time.Second}}, nil
}
func (s *Store) PublicKey(ctx context.Context, deviceID string) (ed25519.PublicKey, error) {
    q := url.Values{}; q.Set("select","public_key,status"); q.Set("id","eq."+deviceID); q.Set("limit","1")
    req, err := http.NewRequestWithContext(ctx,http.MethodGet,s.baseURL+"/rest/v1/devices?"+q.Encode(),nil); if err != nil{return nil,err}
    s.auth(req); resp,err:=s.client.Do(req); if err!=nil{return nil,err}; defer resp.Body.Close()
    if resp.StatusCode!=http.StatusOK{return nil,fmt.Errorf("device lookup failed (%d)",resp.StatusCode)}
    var rows []deviceRow; if err:=json.NewDecoder(io.LimitReader(resp.Body,1<<20)).Decode(&rows);err!=nil{return nil,errors.New("invalid device lookup response")}
    if len(rows)!=1||rows[0].Status!="active"{return nil,errors.New("device is not active")}
    key,err:=base64.StdEncoding.DecodeString(rows[0].PublicKey); if err!=nil||len(key)!=ed25519.PublicKeySize{return nil,errors.New("registered device key is invalid")}
    return ed25519.PublicKey(key),nil
}
func (s *Store) Record(ctx context.Context,deviceID,nonce string,observedAt time.Time,osVersion,agentVersion string) error {
    body:=map[string]any{"p_device_id":deviceID,"p_nonce":nonce,"p_observed_at":observedAt.UTC().Format(time.RFC3339Nano),"p_os_version":osVersion,"p_agent_version":agentVersion}
    raw,err:=json.Marshal(body);if err!=nil{return err}
    req,err:=http.NewRequestWithContext(ctx,http.MethodPost,s.baseURL+"/rest/v1/rpc/record_device_heartbeat",bytes.NewReader(raw));if err!=nil{return err}
    s.auth(req);req.Header.Set("Content-Type","application/json")
    resp,err:=s.client.Do(req);if err!=nil{return err};defer resp.Body.Close()
    if resp.StatusCode<200||resp.StatusCode>=300{_,_=io.Copy(io.Discard,io.LimitReader(resp.Body,4096));return fmt.Errorf("heartbeat database update failed (%d)",resp.StatusCode)}
    return nil
}
func (s *Store) auth(req *http.Request){req.Header.Set("apikey",s.key);req.Header.Set("Authorization","Bearer "+s.key);req.Header.Set("Accept","application/json")}
