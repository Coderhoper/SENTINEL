package pairing
import "testing"
func TestNewClientRequiresTLSOutsideLocalhost(t *testing.T) {
 for _,value:=range []string{"http://example.com","ftp://localhost","not-a-url"} {
  if _,err:=NewClient(value);err==nil {t.Fatalf("expected %q to be rejected",value)}
 }
 if _,err:=NewClient("https://sentinel.example");err!=nil {t.Fatalf("HTTPS URL rejected: %v",err)}
 if _,err:=NewClient("http://localhost:8080");err!=nil {t.Fatalf("localhost URL rejected: %v",err)}
}
