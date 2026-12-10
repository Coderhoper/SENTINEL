package heartbeat

import (
    "bytes"
    "context"
    "crypto/ed25519"
    "crypto/rand"
    "encoding/base64"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "runtime"
    "strings"
    "time"

    "github.com/coderhoper/sentinel/desktop-agent/internal/identity"
)

type Client struct { baseURL string; http *http.Client }
type payload struct { DeviceID string `json:"device_id"`; OSVersion string `json:"os_version"`; AgentVersion string `json:"agent_version"` }

func NewClient(apiURL string) (*Client,error) {
    apiURL=strings.TrimRight(strings.TrimSpace(apiURL),"/")
    u,err:=url.Parse(apiURL)
    if err!=nil||u.Host==""||(u.Scheme!="https"&&!(u.Scheme=="http"&&(u.Hostname()=="localhost"||u.Hostname()=="127.0.0.1"))){return nil,fmt.Errorf("API URL must use HTTPS (HTTP is allowed only for localhost)")}
    return &Client{baseURL:apiURL,http:&http.Client{Timeout:10*time.Second}},nil
}
func (c *Client) Run(ctx context.Context,deviceID string,id *identity.Identity) error {
    if deviceID==""||id==nil||len(id.PrivateKey)!=ed25519.PrivateKeySize{return fmt.Errorf("paired device identity is required")}
    ticker:=time.NewTicker(30*time.Second);defer ticker.Stop()
    for {
        if err:=c.Send(ctx,deviceID,id);err!=nil { fmt.Printf("Heartbeat failed: %v\n",err) } else { fmt.Println("Heartbeat accepted.") }
        select { case <-ctx.Done():return ctx.Err(); case <-ticker.C: }
    }
}
func (c *Client) Send(ctx context.Context,deviceID string,id *identity.Identity) error {
    p:=payload{DeviceID:deviceID,OSVersion:runtime.GOOS+"/"+runtime.GOARCH+" "+runtime.Version(),AgentVersion:"dev"}
    raw,err:=json.Marshal(p);if err!=nil{return err}
    now:=time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
    nonceBytes:=make([]byte,16);if _,err:=rand.Read(nonceBytes);err!=nil{return err}
    nonceBytes[6]=(nonceBytes[6]&0x0f)|0x40;nonceBytes[8]=(nonceBytes[8]&0x3f)|0x80
    h:=hex.EncodeToString(nonceBytes)
    nonce:=h[:8]+"-"+h[8:12]+"-"+h[12:16]+"-"+h[16:20]+"-"+h[20:]
    message:=append([]byte(now+"\n"+nonce+"\n"),raw...)
    signature:=ed25519.Sign(id.PrivateKey,message)
    req,err:=http.NewRequestWithContext(ctx,http.MethodPost,c.baseURL+"/v1/agent/heartbeat",bytes.NewReader(raw));if err!=nil{return err}
    req.Header.Set("Content-Type","application/json")
    req.Header.Set("X-Sentinel-Device",deviceID);req.Header.Set("X-Sentinel-Nonce",nonce);req.Header.Set("X-Sentinel-Timestamp",now);req.Header.Set("X-Sentinel-Signature",base64.StdEncoding.EncodeToString(signature))
    resp,err:=c.http.Do(req);if err!=nil{return err};defer resp.Body.Close()
    if resp.StatusCode!=http.StatusOK{return fmt.Errorf("API rejected heartbeat (HTTP %d)",resp.StatusCode)}
    return nil
}
