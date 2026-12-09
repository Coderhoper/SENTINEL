package protocol

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"testing"
	"time"
)

func TestSignedCommandVerificationAndTamperDetection(t *testing.T) {
	pub,priv,err:=ed25519.GenerateKey(rand.Reader); if err!=nil { t.Fatal(err) }
	c:=Command{ID:"cmd-1",DeviceID:"device-1",Type:"heartbeat",Nonce:"nonce-1",ExpiresAt:time.Now().UTC().Add(time.Minute),Payload:json.RawMessage(`{}`)}
	c,err=Sign(c,priv); if err!=nil { t.Fatal(err) }
	if err=c.Verify(pub,"device-1",time.Now()); err!=nil { t.Fatalf("valid command rejected: %v",err) }
	c.Type="lock_device"
	if err=c.Verify(pub,"device-1",time.Now()); err==nil { t.Fatal("tampered command accepted") }
}

func TestRejectsExpiredUnknownAndWrongDevice(t *testing.T) {
	pub,priv,_:=ed25519.GenerateKey(rand.Reader)
	c:=Command{ID:"1",DeviceID:"d1",Type:"heartbeat",Nonce:"n",ExpiresAt:time.Now().Add(-time.Second),Payload:json.RawMessage(`{}`)}
	c,_=Sign(c,priv)
	if c.Verify(pub,"d1",time.Now())==nil { t.Fatal("expired command accepted") }
	c.ExpiresAt=time.Now().Add(time.Minute); c.Type="run_shell"; c,_=Sign(c,priv)
	if c.Verify(pub,"d1",time.Now())==nil { t.Fatal("unknown command accepted") }
	c.Type="heartbeat"; c,_=Sign(c,priv)
	if c.Verify(pub,"d2",time.Now())==nil { t.Fatal("wrong-device command accepted") }
}
