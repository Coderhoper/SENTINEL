package phoneapproval

import (
	"encoding/json"
	"net/http"

	"github.com/coderhoper/sentinel/backend/internal/auth"
)

type Handler struct{ service *Service }
func NewHandler(service *Service)*Handler{return &Handler{service:service}}

func(h *Handler) RegisterKey(w http.ResponseWriter,r *http.Request){
	user,ok:=auth.UserFromContext(r.Context());if !ok{write(w,401,map[string]string{"error":"authentication required"});return}
	var in struct{PublicKey string `json:"public_key"`}
	if !decode(w,r,&in){return}
	if err:=h.service.RegisterKey(r.Context(),user.ID,in.PublicKey);err!=nil{write(w,400,map[string]string{"error":err.Error()});return}
	write(w,201,map[string]string{"status":"registered"})
}
func(h *Handler) CreateChallenge(w http.ResponseWriter,r *http.Request){
	user,ok:=auth.UserFromContext(r.Context());if !ok{write(w,401,map[string]string{"error":"authentication required"});return}
	var in struct{PairingCode string `json:"pairing_code"`}
	if !decode(w,r,&in){return}
	result,err:=h.service.CreateChallenge(r.Context(),user.ID,r.PathValue("id"),in.PairingCode)
	if err!=nil{write(w,400,map[string]string{"error":err.Error()});return}
	write(w,201,result)
}
func(h *Handler) Approve(w http.ResponseWriter,r *http.Request){
	user,ok:=auth.UserFromContext(r.Context());if !ok{write(w,401,map[string]string{"error":"authentication required"});return}
	var in struct{PairingCode string `json:"pairing_code"`;ChallengeID string `json:"challenge_id"`;Challenge string `json:"challenge"`;Signature string `json:"signature"`}
	if !decode(w,r,&in){return}
	result,err:=h.service.VerifyAndApprove(r.Context(),user.ID,r.PathValue("id"),in.ChallengeID,in.Challenge,in.PairingCode,in.Signature)
	if err!=nil{write(w,409,map[string]string{"error":err.Error()});return}
	write(w,200,result)
}
func decode(w http.ResponseWriter,r *http.Request,v any)bool{
	r.Body=http.MaxBytesReader(w,r.Body,16<<10);defer r.Body.Close()
	dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields()
	if err:=dec.Decode(v);err!=nil{write(w,400,map[string]string{"error":"invalid request body"});return false}
	return true
}
func write(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");w.WriteHeader(status);_=json.NewEncoder(w).Encode(v)}
