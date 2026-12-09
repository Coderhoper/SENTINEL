package commands

import("encoding/json";"testing")
func TestValidatePayloadAllowlistAndStrictFields(t *testing.T){
 cases:=[]struct{kind,payload string;ok bool}{
 {"heartbeat",`{}`,true},{"collect_status",`{}`,true},{"report_location",`{"latitude":-1.2,"longitude":36.8,"accuracy_meters":20}`,true},
 {"list_files",`{"root_token":"docs","path":"reports/a.txt"}`,true},{"list_files",`{"root_token":"docs","path":"../secret"}`,false},
 {"heartbeat",`{"command":"powershell"}`,false},{"run_shell",`{}`,false},{"report_location",`{"latitude":100,"longitude":0,"accuracy_meters":1}`,false},
 }
 for _,tc:=range cases{err:=validatePayload(tc.kind,json.RawMessage(tc.payload));if (err==nil)!=tc.ok{t.Errorf("%s %s: err=%v",tc.kind,tc.payload,err)}}
}
