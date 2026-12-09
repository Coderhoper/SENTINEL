package pairing

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/coderhoper/sentinel/backend/internal/auth"
)

type Handler struct { service *Service; limiter *startLimiter }
func NewHandler(service *Service) *Handler { return &Handler{service:service,limiter:newStartLimiter(10,time.Minute)} }

func (h *Handler) Start(w http.ResponseWriter,r *http.Request) {
	host,_,err:=net.SplitHostPort(r.RemoteAddr);if err!=nil{host=r.RemoteAddr}
	if !h.limiter.allow(host,time.Now()){write(w,http.StatusTooManyRequests,map[string]string{"error":"pairing start rate limit exceeded"});return}
	var in StartInput
	if !decode(w,r,&in) { return }
	result,err:=h.service.Start(r.Context(),in)
	if err!=nil { write(w,http.StatusBadRequest,map[string]string{"error":err.Error()}); return }
	write(w,http.StatusCreated,result)
}
func (h *Handler) Approve(w http.ResponseWriter,r *http.Request) {
	user,ok:=auth.UserFromContext(r.Context()); if !ok { write(w,http.StatusUnauthorized,map[string]string{"error":"authentication required"}); return }
	id:=r.PathValue("id")
	var body struct { Code string `json:"pairing_code"` }
	if !decode(w,r,&body) { return }
	result,err:=h.service.Approve(r.Context(),id,body.Code,user.ID)
	if err!=nil { write(w,http.StatusConflict,map[string]string{"error":err.Error()}); return }
	if result["status"] != "approved" { write(w,http.StatusConflict,result); return }
	write(w,http.StatusOK,result)
}
func (h *Handler) Claim(w http.ResponseWriter,r *http.Request) {
	id:=r.PathValue("id")
	var body struct { PollSecret string `json:"poll_secret"` }
	if !decode(w,r,&body) { return }
	result,err:=h.service.Claim(r.Context(),id,body.PollSecret)
	if err!=nil { write(w,http.StatusUnauthorized,map[string]string{"error":"pairing credentials rejected"}); return }
	write(w,http.StatusOK,result)
}
func decode(w http.ResponseWriter,r *http.Request,v any) bool {
	r.Body=http.MaxBytesReader(w,r.Body,16<<10); defer r.Body.Close()
	dec:=json.NewDecoder(r.Body); dec.DisallowUnknownFields()
	if err:=dec.Decode(v); err!=nil { write(w,http.StatusBadRequest,map[string]string{"error":"invalid request body"}); return false }
	var trailing any
	if err:=dec.Decode(&trailing); err!=io.EOF { write(w,http.StatusBadRequest,map[string]string{"error":"request must contain one JSON object"});return false }
	return true
}
func write(w http.ResponseWriter,status int,v any) { w.Header().Set("Content-Type","application/json"); w.Header().Set("Cache-Control","no-store"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(v) }

type rateEntry struct{window time.Time;count int}
type startLimiter struct{mu sync.Mutex;entries map[string]rateEntry;limit int;window time.Duration}
func newStartLimiter(limit int,window time.Duration)*startLimiter{return &startLimiter{entries:make(map[string]rateEntry),limit:limit,window:window}}
func(l *startLimiter)allow(key string,now time.Time)bool{
	l.mu.Lock();defer l.mu.Unlock()
	if len(l.entries)>10000 { for k,v:=range l.entries { if now.Sub(v.window)>2*l.window { delete(l.entries,k) } } }
	e:=l.entries[key];if e.window.IsZero()||now.Sub(e.window)>=l.window {e=rateEntry{window:now}}
	if e.count>=l.limit {l.entries[key]=e;return false};e.count++;l.entries[key]=e;return true
}
