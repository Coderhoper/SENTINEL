package commands

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

func TestSignCreatesVerifiableEnvelope(t *testing.T){
	pub,priv,_:=ed25519.GenerateKey(rand.Reader)
	e:=Envelope{ID:"c1",DeviceID:"d1",Type:"heartbeat",Nonce:"n1",ExpiresAt:time.Now().UTC().Add(time.Minute),Payload:json.RawMessage(`{}`)}
	signed,err:=Sign(e,priv);if err!=nil{t.Fatal(err)}
	sig,err:=base64Decode(signed.Signature);if err!=nil{t.Fatal(err)}
	body,_:=json.Marshal(signedFields{signed.ID,signed.DeviceID,signed.Type,signed.Nonce,signed.ExpiresAt.UTC(),signed.Payload})
	if !ed25519.Verify(pub,body,sig){t.Fatal("signature did not verify")}
}
func TestSignRejectsShellAndLongExpiry(t *testing.T){
	_,priv,_:=ed25519.GenerateKey(rand.Reader)
	e:=Envelope{ID:"c1",DeviceID:"d1",Type:"run_shell",Nonce:"n1",ExpiresAt:time.Now().Add(time.Minute),Payload:json.RawMessage(`{}`)}
	if _,err:=Sign(e,priv);err==nil{t.Fatal("arbitrary command type accepted")}
	e.Type="heartbeat";e.ExpiresAt=time.Now().Add(time.Hour)
	if _,err:=Sign(e,priv);err==nil{t.Fatal("long-lived command accepted")}
}
func base64Decode(s string)([]byte,error){return base64.RawURLEncoding.DecodeString(s)}
