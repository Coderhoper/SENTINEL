package commands

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"
)

type Service struct{baseURL,key string;signingKey ed25519.PrivateKey;client *http.Client}
type Device struct{ID string `json:"id"`;PublicKey string `json:"public_key"`;Status string `json:"status"`}
type CreateInput struct{DeviceID string `json:"device_id"`;Type string `json:"command_type"`;Payload json.RawMessage `json:"payload"`}
type CreateResult struct{ID string `json:"id"`;Status string `json:"status"`;ExpiresAt time.Time `json:"expires_at"`}
func NewService(projectURL,serviceKey string,signingKey ed25519.PrivateKey)(*Service,error){
 projectURL=strings.TrimRight(strings.TrimSpace(projectURL),"/");u,err:=url.Parse(projectURL)
 if err!=nil||u.Host==""||(u.Scheme!="https"&&!(u.Scheme=="http"&&(u.Hostname()=="localhost"||u.Hostname()=="127.0.0.1"))){return nil,errors.New("Supabase URL must use HTTPS outside localhost")}
 if strings.TrimSpace(serviceKey)==""||len(signingKey)!=ed25519.PrivateKeySize{return nil,errors.New("service role key and Ed25519 signing key are required")}
 return &Service{baseURL:projectURL,key:strings.TrimSpace(serviceKey),signingKey:signingKey,client:&http.Client{Timeout:8*time.Second}},nil
}
func(s *Service)Create(ctx context.Context,userID string,in CreateInput)(CreateResult,error){
 if !validUUID(in.DeviceID)||strings.TrimSpace(userID)==""{return CreateResult{},errors.New("invalid device or owner")}
 if err:=validatePayload(in.Type,in.Payload);err!=nil{return CreateResult{},err}
 var devices []Device
 path:="/rest/v1/devices?select=id,public_key,status&id=eq."+url.QueryEscape(in.DeviceID)+"&user_id=eq."+url.QueryEscape(userID)
 if err:=s.request(ctx,http.MethodGet,path,nil,&devices);err!=nil{return CreateResult{},err}
 if len(devices)!=1||devices[0].Status!="active"{return CreateResult{},errors.New("active owned device not found")}
 id,err:=newUUID();if err!=nil{return CreateResult{},err};nonce,err:=newUUID();if err!=nil{return CreateResult{},err}
 expires:=time.Now().UTC().Add(2*time.Minute)
 envelope,err:=Sign(Envelope{ID:id,DeviceID:in.DeviceID,Type:in.Type,Nonce:nonce,ExpiresAt:expires,Payload:in.Payload},s.signingKey);if err!=nil{return CreateResult{},err}
 row:=map[string]any{"id":id,"device_id":in.DeviceID,"user_id":userID,"command_type":in.Type,"payload":in.Payload,"nonce":nonce,"status":"queued","signature":envelope.Signature,"expires_at":expires.Format(time.RFC3339Nano)}
 if err:=s.request(ctx,http.MethodPost,"/rest/v1/commands",row,nil);err!=nil{return CreateResult{},err}
 return CreateResult{ID:id,Status:"queued",ExpiresAt:expires},nil
}
func validatePayload(kind string,raw json.RawMessage)error{
 if len(raw)==0||!json.Valid(raw){return errors.New("payload must be valid JSON")}
 switch kind{
 case "heartbeat","collect_status":var p struct{};return strict(raw,&p)
 case "report_location":var p struct{Latitude float64 `json:"latitude"`;Longitude float64 `json:"longitude"`;Accuracy float64 `json:"accuracy_meters"`};if err:=strict(raw,&p);err!=nil{return err};if p.Latitude < -90||p.Latitude>90||p.Longitude < -180||p.Longitude>180||p.Accuracy<0{return errors.New("invalid location values")};return nil
 case "list_files","move_to_quarantine":var p struct{RootToken string `json:"root_token"`;Path string `json:"path"`};if err:=strict(raw,&p);err!=nil{return err};clean:=strings.ReplaceAll(p.Path,"\\\\","/");if strings.TrimSpace(p.RootToken)==""||strings.TrimSpace(clean)==""||strings.HasPrefix(clean,"/"){return errors.New("root_token and safe relative path are required")};for _,part:=range strings.Split(clean,"/"){if part==".."||part=="."{return errors.New("unsafe relative path")}};return nil
 default:return errors.New("command type is not enabled")
 }
}
func strict(raw []byte,out any)error{d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if err:=d.Decode(out);err!=nil{return errors.New("invalid command payload")};var extra any;if err:=d.Decode(&extra);err!=io.EOF{return errors.New("payload must contain one JSON object")};return nil}
func(s *Service)request(ctx context.Context,method,path string,body,out any)error{
 var reader io.Reader;if body!=nil{b,err:=json.Marshal(body);if err!=nil{return err};reader=bytes.NewReader(b)}
 req,err:=http.NewRequestWithContext(ctx,method,s.baseURL+path,reader);if err!=nil{return err};req.Header.Set("apikey",s.key);req.Header.Set("Authorization","Bearer "+s.key);req.Header.Set("Accept","application/json");if body!=nil{req.Header.Set("Content-Type","application/json")};if method==http.MethodPost{req.Header.Set("Prefer","return=minimal")}
 resp,err:=s.client.Do(req);if err!=nil{return err};defer resp.Body.Close();raw,err:=io.ReadAll(io.LimitReader(resp.Body,1<<20));if err!=nil{return err};if resp.StatusCode<200||resp.StatusCode>=300{return fmt.Errorf("command database request failed (%d)",resp.StatusCode)};if out!=nil&&len(raw)>0{if err:=json.Unmarshal(raw,out);err!=nil{return errors.New("invalid command database response")}};return nil
}
func newUUID()(string,error){b:=make([]byte,16);if _,err:=rand.Read(b);err!=nil{return "",err};b[6]=(b[6]&0x0f)|0x40;b[8]=(b[8]&0x3f)|0x80;h:=hex.EncodeToString(b);return h[:8]+"-"+h[8:12]+"-"+h[12:16]+"-"+h[16:20]+"-"+h[20:],nil}
func DecodePrivateKey(encoded string)(ed25519.PrivateKey,error){raw,err:=base64.StdEncoding.DecodeString(strings.TrimSpace(encoded));if err!=nil||len(raw)!=ed25519.PrivateKeySize{return nil,errors.New("signing key must be base64-encoded Ed25519 private key")};return ed25519.PrivateKey(raw),nil}
func validUUID(v string)bool{if len(v)!=36{return false};_,err:=hex.DecodeString(strings.ReplaceAll(v,"-",""));return err==nil}
