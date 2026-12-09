package pairing

import (
	"context"
	"encoding/json"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"crypto/ed25519"
	"crypto/rand"
)

func TestStartCreatesShortLivedPairingSession(t *testing.T) {
	pub,_,_:=ed25519.GenerateKey(rand.Reader)
	var got map[string]any
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.Method!=http.MethodPost || !strings.Contains(r.URL.Path,"pairing_sessions") { t.Fatalf("unexpected request %s %s",r.Method,r.URL.Path) }
		if r.Header.Get("Authorization")!="Bearer service-test" { t.Fatal("service credential missing") }
		_ = jsonNewDecoder(r).Decode(&got)
		w.Header().Set("Content-Type","application/json"); w.WriteHeader(http.StatusCreated); _,_=w.Write([]byte(`[{"id":"00000000-0000-4000-8000-000000000001"}]`))
	}))
	defer server.Close()
	s,err:=NewService(server.URL,"service-test"); if err!=nil{t.Fatal(err)}
	out,err:=s.Start(context.Background(),StartInput{DeviceName:"Test PC",Platform:"windows",PublicKey:base64.StdEncoding.EncodeToString(pub)})
	if err!=nil{t.Fatal(err)}
	if len(out.PairingCode)!=6 || len(out.PollSecret)<40 || out.SessionID=="" {t.Fatalf("invalid start result: %+v",out)}
	if got["device_name"]!="Test PC" || got["platform"]!="windows" {t.Fatalf("unexpected payload: %#v",got)}
}
func jsonNewDecoder(r *http.Request) *json.Decoder { return json.NewDecoder(r.Body) }

func TestStartRejectsInvalidPublicKey(t *testing.T) {
	s,_:=NewService("https://example.supabase.co","service")
	_,err:=s.Start(context.Background(),StartInput{DeviceName:"PC",Platform:"windows",PublicKey:"bad"})
	if err==nil{t.Fatal("expected invalid key error")}
}
