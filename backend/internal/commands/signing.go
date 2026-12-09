package commands

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"
)

type Envelope struct {
	ID string `json:"id"`
	DeviceID string `json:"device_id"`
	Type string `json:"type"`
	Nonce string `json:"nonce"`
	ExpiresAt time.Time `json:"expires_at"`
	Payload json.RawMessage `json:"payload"`
	Signature string `json:"signature"`
}
type signedFields struct {
	ID string `json:"id"`
	DeviceID string `json:"device_id"`
	Type string `json:"type"`
	Nonce string `json:"nonce"`
	ExpiresAt time.Time `json:"expires_at"`
	Payload json.RawMessage `json:"payload"`
}
var allowed=map[string]bool{"heartbeat":true,"collect_status":true,"report_location":true,"list_files":true,"move_to_quarantine":true,"download_file":true,"upload_file":true,"lock_device":true}

func Sign(e Envelope,key ed25519.PrivateKey)(Envelope,error){
	if len(key)!=ed25519.PrivateKeySize{return e,errors.New("invalid Ed25519 private key")}
	if e.ID==""||e.DeviceID==""||e.Nonce==""||!allowed[e.Type]{return e,errors.New("invalid command envelope")}
	if len(e.Payload)==0||!json.Valid(e.Payload){return e,errors.New("invalid command payload")}
	now:=time.Now().UTC(); if !e.ExpiresAt.After(now)||e.ExpiresAt.After(now.Add(10*time.Minute)){return e,errors.New("command expiry outside policy")}
	body,err:=json.Marshal(signedFields{e.ID,e.DeviceID,e.Type,e.Nonce,e.ExpiresAt.UTC(),e.Payload});if err!=nil{return e,err}
	e.Signature=base64.RawURLEncoding.EncodeToString(ed25519.Sign(key,body));return e,nil
}
