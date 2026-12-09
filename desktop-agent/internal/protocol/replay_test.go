package protocol
import "testing"
func TestReplayGuard(t *testing.T){g:=NewReplayGuard(2);if err:=g.Accept("a");err!=nil{t.Fatal(err)};if err:=g.Accept("a");err==nil{t.Fatal("replay accepted")};_ = g.Accept("b");_ = g.Accept("c");if err:=g.Accept("a");err!=nil{t.Fatalf("bounded cache should evict old nonce: %v",err)}}
