package pairing

import (
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestStartLimiter(t *testing.T){l:=newStartLimiter(2,time.Minute);now:=time.Now();if !l.allow("127.0.0.1",now)||!l.allow("127.0.0.1",now){t.Fatal("requests unexpectedly limited")};if l.allow("127.0.0.1",now){t.Fatal("rate limit not enforced")};if !l.allow("127.0.0.1",now.Add(time.Minute)){t.Fatal("window did not reset")}}
func TestDecodeRejectsUnknownAndTrailingJSON(t *testing.T){for _,body:=range []string{"{\"device_name\":\"x\",\"unknown\":true}","{\"device_name\":\"x\"} {}","{\"device_name\":"}{r:=httptest.NewRecorder();req:=httptest.NewRequest("POST","/",strings.NewReader(body));var target StartInput;if decode(r,req,&target){t.Fatalf("accepted invalid body %q",body)}}}
