package pairing

import (
 "bytes"
 "context"
 "encoding/base64"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"
 "github.com/coderhoper/sentinel/desktop-agent/internal/identity"
)
type Client struct { baseURL string; http *http.Client }
type startResponse struct {
 SessionID string `json:"session_id"`
 PairingCode string `json:"pairing_code"`
 PollSecret string `json:"poll_secret"`
 ExpiresAt time.Time `json:"expires_at"`
}
type claimResponse struct { Status string `json:"status"`; DeviceID string `json:"device_id"` }
func NewClient(apiURL string)(*Client,error) {
 apiURL=strings.TrimRight(strings.TrimSpace(apiURL),"/")
 u,err:=url.Parse(apiURL)
 if err!=nil || u.Host=="" || (u.Scheme!="https" && !(u.Scheme=="http" && (u.Hostname()=="localhost" || u.Hostname()=="127.0.0.1"))) {
  return nil,errors.New("API URL must use HTTPS (HTTP is allowed only for localhost)")
 }
 return &Client{baseURL:apiURL,http:&http.Client{Timeout:10*time.Second}},nil
}
func (c *Client) Pair(ctx context.Context,deviceName,platform string,id *identity.Identity,onCode func(string, string))(string,error) {
 body:=map[string]string{"device_name":deviceName,"platform":platform,"public_key":base64.StdEncoding.EncodeToString(id.PublicKey)}
 raw,err:=json.Marshal(body); if err!=nil{return "",err}
 req,err:=http.NewRequestWithContext(ctx,http.MethodPost,c.baseURL+"/v1/pairing/sessions",bytes.NewReader(raw)); if err!=nil{return "",err}
 req.Header.Set("Content-Type","application/json")
 resp,err:=c.http.Do(req); if err!=nil{return "",fmt.Errorf("start pairing: %w",err)}
 var started startResponse
 if err:=decodeResponse(resp,&started);err!=nil{return "",err}
 if started.SessionID=="" || started.PairingCode=="" || started.PollSecret=="" {return "",errors.New("API returned incomplete pairing credentials")}
 if onCode!=nil {onCode(started.PairingCode, started.SessionID)}
 ticker:=time.NewTicker(2*time.Second); defer ticker.Stop()
 for {
  if time.Now().After(started.ExpiresAt) {return "",errors.New("pairing session expired; start a new pairing session")}
  select {
  case <-ctx.Done(): return "",ctx.Err()
  case <-ticker.C:
   payload,_:=json.Marshal(map[string]string{"poll_secret":started.PollSecret})
   claimReq,err:=http.NewRequestWithContext(ctx,http.MethodPost,c.baseURL+"/v1/pairing/sessions/"+started.SessionID+"/claim",bytes.NewReader(payload))
   if err!=nil{return "",err}; claimReq.Header.Set("Content-Type","application/json")
   claimResp,err:=c.http.Do(claimReq); if err!=nil {continue}
   var claimed claimResponse
   if err:=decodeResponse(claimResp,&claimed);err!=nil {continue}
   if claimed.Status=="claimed" && claimed.DeviceID!="" {return claimed.DeviceID,nil}
  }
 }
}
func decodeResponse(resp *http.Response,out any)error {
 defer resp.Body.Close()
 data,err:=io.ReadAll(io.LimitReader(resp.Body,1<<20)); if err!=nil{return err}
 if resp.StatusCode<200 || resp.StatusCode>=300 {return fmt.Errorf("Sentinel API rejected request (HTTP %d)",resp.StatusCode)}
 if err:=json.Unmarshal(data,out);err!=nil{return errors.New("Sentinel API returned an invalid response")}
 return nil
}
