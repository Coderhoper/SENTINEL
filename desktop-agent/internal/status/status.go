package status
import("os";"runtime";"time")
type Snapshot struct{Platform string `json:"platform"`;Architecture string `json:"architecture"`;Hostname string `json:"hostname"`;AgentVersion string `json:"agent_version"`;ObservedAt time.Time `json:"observed_at"`}
func Collect(version string)Snapshot{host,_:=os.Hostname();return Snapshot{Platform:runtime.GOOS,Architecture:runtime.GOARCH,Hostname:host,AgentVersion:version,ObservedAt:time.Now().UTC()}}
