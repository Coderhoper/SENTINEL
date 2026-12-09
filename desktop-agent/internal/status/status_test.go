package status
import("runtime";"testing")
func TestCollect(t *testing.T){s:=Collect("test");if s.Platform!=runtime.GOOS||s.Architecture!=runtime.GOARCH||s.AgentVersion!="test"||s.ObservedAt.IsZero(){t.Fatalf("bad snapshot: %#v",s)}}
