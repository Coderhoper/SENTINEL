package phoneapproval

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Service struct { baseURL, serviceKey string; client *http.Client }
type Challenge struct { ID string `json:"id"`; Challenge string `json:"challenge"`; ExpiresAt time.Time `json:"expires_at"` }
type challengeRow struct { ID string `json:"id"`; ChallengeHash string `json:"challenge_hash"`; PairingCodeHash string `json:"pairing_code_hash"`; ExpiresAt time.Time `json:"expires_at"`; ConsumedAt *time.Time `json:"consumed_at"`; UserID string `json:"user_id"`; PairingSessionID string `json:"pairing_session_id"` }
type keyRow struct { PublicKey string `json:"public_key"` }

func NewService(projectURL, serviceKey string) (*Service,error) {
	projectURL=strings.TrimRight(strings.TrimSpace(projectURL),"/")
	u,err:=url.Parse(projectURL)
	if err!=nil || u.Host=="" || (u.Scheme!="https" && !(u.Scheme=="http" && (u.Hostname()=="localhost" || u.Hostname()=="127.0.0.1"))) { return nil,errors.New("Supabase URL must use HTTPS outside localhost") }
	if strings.TrimSpace(serviceKey)=="" { return nil,errors.New("Supabase service role key is required") }
	return &Service{baseURL:projectURL,serviceKey:strings.TrimSpace(serviceKey),client:&http.Client{Timeout:8*time.Second}},nil
}

func (s *Service) RegisterKey(ctx context.Context,userID,pubB64 string) error {
	der,err:=base64.StdEncoding.DecodeString(pubB64); if err!=nil{return errors.New("public_key must be base64 DER")}
	pub,err:=x509.ParsePKIXPublicKey(der); if err!=nil{return errors.New("invalid phone public key")}
	key,ok:=pub.(*ecdsa.PublicKey); if !ok || key.Curve.Params().Name!="P-256" { return errors.New("phone public key must be ECDSA P-256") }
	sum:=sha256.Sum256(der)
	body:=map[string]any{"user_id":userID,"public_key":pubB64,"key_fingerprint":hex.EncodeToString(sum[:]),"status":"active"}
	return s.request(ctx,http.MethodPost,"/rest/v1/trusted_phone_keys?on_conflict=user_id,key_fingerprint",body,nil,"resolution=merge-duplicates,return=minimal")
}

func (s *Service) CreateChallenge(ctx context.Context,userID,sessionID,code string) (Challenge,error) {
	if !validUUID(sessionID) || len(code)!=6 { return Challenge{},errors.New("invalid pairing session or code") }
	raw:=make([]byte,32); if _,err:=rand.Read(raw); err!=nil{return Challenge{},err}
	challenge:=base64.RawURLEncoding.EncodeToString(raw)
	expires:=time.Now().UTC().Add(90*time.Second)
	body:=map[string]any{"user_id":userID,"pairing_session_id":sessionID,"challenge_hash":hash(challenge),"pairing_code_hash":hash(code),"expires_at":expires.Format(time.RFC3339Nano)}
	var rows []struct{ID string `json:"id"`}
	if err:=s.request(ctx,http.MethodPost,"/rest/v1/phone_approval_challenges?select=id",body,&rows,"return=representation"); err!=nil{return Challenge{},err}
	if len(rows)!=1 || !validUUID(rows[0].ID){return Challenge{},errors.New("challenge was not created")}
	return Challenge{ID:rows[0].ID,Challenge:challenge,ExpiresAt:expires},nil
}

func (s *Service) VerifyAndApprove(ctx context.Context,userID,sessionID,challengeID,challenge,code,signatureB64 string) (map[string]any,error) {
	if !validUUID(sessionID)||!validUUID(challengeID)||len(code)!=6{return nil,errors.New("invalid approval request")}
	var challenges []challengeRow
	path:="/rest/v1/phone_approval_challenges?id=eq."+url.QueryEscape(challengeID)+"&select=id,user_id,pairing_session_id,challenge_hash,pairing_code_hash,expires_at,consumed_at&limit=1"
	if err:=s.request(ctx,http.MethodGet,path,nil,&challenges,"");err!=nil{return nil,err}
	if len(challenges)!=1{return nil,errors.New("approval challenge not found")}
	c:=challenges[0]
	if c.UserID!=userID || c.PairingSessionID!=sessionID || c.ConsumedAt!=nil || !c.ExpiresAt.After(time.Now()) || c.ChallengeHash!=hash(challenge) || c.PairingCodeHash!=hash(code){return nil,errors.New("approval challenge is invalid or expired")}
	var keys []keyRow
	keyPath:="/rest/v1/trusted_phone_keys?user_id=eq."+url.QueryEscape(userID)+"&status=eq.active&select=public_key&limit=1"
	if err:=s.request(ctx,http.MethodGet,keyPath,nil,&keys,"");err!=nil{return nil,err}
	if len(keys)!=1{return nil,errors.New("no active trusted phone key")}
	der,err:=base64.StdEncoding.DecodeString(keys[0].PublicKey);if err!=nil{return nil,errors.New("stored phone key is invalid")}
	parsed,err:=x509.ParsePKIXPublicKey(der);if err!=nil{return nil,errors.New("stored phone key is invalid")}
	pub,ok:=parsed.(*ecdsa.PublicKey);if !ok{return nil,errors.New("stored phone key type is invalid")}
	sig,err:=base64.StdEncoding.DecodeString(signatureB64);if err!=nil{return nil,errors.New("invalid approval signature encoding")}
	challengeBytes,err:=base64.RawURLEncoding.DecodeString(challenge);if err!=nil{return nil,errors.New("invalid challenge encoding")}
	digest:=sha256.Sum256(challengeBytes)
	if !ecdsa.VerifyASN1(pub,digest[:],sig){return nil,errors.New("phone signature verification failed")}
	var result map[string]any
	err=s.request(ctx,http.MethodPost,"/rest/v1/rpc/consume_phone_approval_and_approve",map[string]any{
		"p_challenge_id":challengeID,"p_challenge_hash":hash(challenge),"p_user_id":userID,"p_session_id":sessionID,"p_code_hash":hash(code),
	},&result,"")
	if err!=nil{return nil,err}
	if result["status"]!="approved"{return result,fmt.Errorf("approval rejected: %v",result["status"])}
	return result,nil
}

func (s *Service) request(ctx context.Context,method,path string,body,out any,prefer string) error {
	var reader io.Reader
	if body!=nil { data,err:=json.Marshal(body);if err!=nil{return err};reader=bytes.NewReader(data) }
	req,err:=http.NewRequestWithContext(ctx,method,s.baseURL+path,reader);if err!=nil{return err}
	req.Header.Set("apikey",s.serviceKey);req.Header.Set("Authorization","Bearer "+s.serviceKey);req.Header.Set("Accept","application/json")
	if body!=nil {req.Header.Set("Content-Type","application/json")}
	if prefer!="" {req.Header.Set("Prefer",prefer)}
	resp,err:=s.client.Do(req);if err!=nil{return err};defer resp.Body.Close()
	raw,err:=io.ReadAll(io.LimitReader(resp.Body,1<<20));if err!=nil{return err}
	if resp.StatusCode<200||resp.StatusCode>=300{return fmt.Errorf("phone approval database request failed (%d)",resp.StatusCode)}
	if out!=nil&&len(raw)>0 {if err:=json.Unmarshal(raw,out);err!=nil{return errors.New("invalid phone approval database response")}}
	return nil
}
func hash(v string)string{sum:=sha256.Sum256([]byte(v));return hex.EncodeToString(sum[:])}
func validUUID(v string)bool{if len(v)!=36{return false};_,err:=hex.DecodeString(strings.ReplaceAll(v,"-",""));return err==nil}
