package pairing

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/coderhoper/sentinel/backend/internal/auth"
)

type Handler struct { service *Service }
func NewHandler(service *Service) *Handler { return &Handler{service:service} }

func (h *Handler) Start(w http.ResponseWriter,r *http.Request) {
	var in StartInput
	if !decode(w,r,&in) { return }
	result,err:=h.service.Start(r.Context(),in)
	if err!=nil { write(w,http.StatusBadRequest,map[string]string{"error":err.Error()}); return }
	write(w,http.StatusCreated,result)
}
func (h *Handler) Approve(w http.ResponseWriter,r *http.Request) {
	user,ok:=auth.UserFromContext(r.Context()); if !ok { write(w,http.StatusUnauthorized,map[string]string{"error":"authentication required"}); return }
	id:=strings.TrimPrefix(r.URL.Path,"/v1/pairing/sessions/"); id=strings.TrimSuffix(id,"/approve")
	var body struct { Code string `json:"pairing_code"` }
	if !decode(w,r,&body) { return }
	result,err:=h.service.Approve(r.Context(),id,body.Code,user.ID)
	if err!=nil { write(w,http.StatusConflict,map[string]string{"error":err.Error()}); return }
	write(w,http.StatusOK,result)
}
func (h *Handler) Claim(w http.ResponseWriter,r *http.Request) {
	id:=strings.TrimPrefix(r.URL.Path,"/v1/pairing/sessions/"); id=strings.TrimSuffix(id,"/claim")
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
	return true
}
func write(w http.ResponseWriter,status int,v any) { w.Header().Set("Content-Type","application/json"); w.Header().Set("Cache-Control","no-store"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(v) }
