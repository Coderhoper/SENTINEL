package heartbeat

import (
    "crypto/ed25519"
    "encoding/base64"
    "encoding/json"
    "io"
    "net/http"
    "strings"
    "time"
)

type Handler struct { store *Store }
type payload struct { DeviceID string `json:"device_id"`; OSVersion string `json:"os_version"`; AgentVersion string `json:"agent_version"` }

func NewHandler(store *Store) *Handler { return &Handler{store:store} }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost { http.Error(w,"method not allowed",http.StatusMethodNotAllowed); return }
    deviceID := strings.TrimSpace(r.Header.Get("X-Sentinel-Device"))
    nonce := strings.TrimSpace(r.Header.Get("X-Sentinel-Nonce"))
    timestamp := strings.TrimSpace(r.Header.Get("X-Sentinel-Timestamp"))
    signature := strings.TrimSpace(r.Header.Get("X-Sentinel-Signature"))
    observedAt, err := time.Parse(time.RFC3339, timestamp)
    if !validUUID(deviceID) || !validUUID(nonce) || err != nil || signature == "" || time.Since(observedAt) > 2*time.Minute || time.Until(observedAt) > 30*time.Second {
        http.Error(w,"invalid heartbeat authentication headers",http.StatusUnauthorized); return
    }
    raw, err := io.ReadAll(http.MaxBytesReader(w,r.Body,16<<10))
    if err != nil { http.Error(w,"invalid heartbeat body",http.StatusBadRequest); return }
    var p payload
    dec := json.NewDecoder(strings.NewReader(string(raw))); dec.DisallowUnknownFields()
    if err := dec.Decode(&p); err != nil || p.DeviceID != deviceID || len(p.OSVersion)>120 || len(p.AgentVersion)>50 {
        http.Error(w,"invalid heartbeat payload",http.StatusBadRequest); return
    }
    sig, err := base64.StdEncoding.DecodeString(signature)
    if err != nil || len(sig)!=ed25519.SignatureSize { http.Error(w,"invalid heartbeat signature",http.StatusUnauthorized); return }
    pub, err := h.store.PublicKey(r.Context(),deviceID)
    if err != nil { http.Error(w,"device authentication failed",http.StatusUnauthorized); return }
    message := []byte(timestamp+"\n"+nonce+"\n")
    message = append(message,raw...)
    if !ed25519.Verify(pub,message,sig) { http.Error(w,"invalid heartbeat signature",http.StatusUnauthorized); return }
    if err := h.store.Record(r.Context(),deviceID,nonce,observedAt,p.OSVersion,p.AgentVersion); err != nil {
        http.Error(w,"heartbeat rejected",http.StatusConflict); return
    }
    w.Header().Set("Content-Type","application/json")
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write([]byte("{\"accepted\":true}"))
}
func validUUID(v string) bool { if len(v)!=36{return false}; for i,c:=range v { if i==8||i==13||i==18||i==23 { if c!='-' {return false}; continue }; if !((c>='0'&&c<='9')||(c>='a'&&c<='f')||(c>='A'&&c<='F')) {return false} }; return true }
