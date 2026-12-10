package devices

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Service struct { baseURL, serviceKey string; client *http.Client }

type Device struct {
	ID string `json:"id"`
	DeviceName string `json:"device_name"`
	Platform string `json:"platform"`
	Status string `json:"status"`
	EnrolledAt *time.Time `json:"enrolled_at"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	Online bool `json:"is_online"`
	StatusObservedAt *time.Time `json:"status_observed_at"`
}

type deviceRow struct {
	ID string `json:"id"`
	DeviceName string `json:"device_name"`
	Platform string `json:"platform"`
	Status string `json:"status"`
	EnrolledAt *time.Time `json:"enrolled_at"`
	LastSeenAt *time.Time `json:"last_seen_at"`
}
type statusRow struct {
	DeviceID string `json:"device_id"`
	Online bool `json:"is_online"`
	ObservedAt time.Time `json:"observed_at"`
}

func NewService(projectURL, serviceKey string) (*Service,error) {
	projectURL=strings.TrimRight(strings.TrimSpace(projectURL),"/")
	u,err:=url.Parse(projectURL)
	if err!=nil || u.Host=="" || (u.Scheme!="https" && !(u.Scheme=="http" && (u.Hostname()=="localhost" || u.Hostname()=="127.0.0.1"))) { return nil,errors.New("Supabase URL must use HTTPS outside localhost") }
	if strings.TrimSpace(serviceKey)=="" { return nil,errors.New("Supabase service role key is required") }
	return &Service{baseURL:projectURL,serviceKey:strings.TrimSpace(serviceKey),client:&http.Client{Timeout:8*time.Second}},nil
}

func (s *Service) List(ctx context.Context,userID string) ([]Device,error) {
	if strings.TrimSpace(userID)=="" { return nil,errors.New("authenticated user ID is required") }
	filter:=url.Values{}
	filter.Set("select","id,device_name,platform,status,enrolled_at,last_seen_at")
	filter.Set("user_id","eq."+userID)
	filter.Set("order","created_at.desc")
	var rows []deviceRow
	if err:=s.get(ctx,"/rest/v1/devices?"+filter.Encode(),&rows); err!=nil { return nil,err }
	out:=make([]Device,0,len(rows))
	for _,r:=range rows { out=append(out,Device{ID:r.ID,DeviceName:r.DeviceName,Platform:r.Platform,Status:r.Status,EnrolledAt:r.EnrolledAt,LastSeenAt:r.LastSeenAt}) }
	if len(out)==0 { return out,nil }

	// Fetch status only for the already owner-filtered device IDs.
	ids:=make([]string,0,len(out)); for _,d:=range out { ids=append(ids,d.ID) }
	statusFilter:=url.Values{}
	statusFilter.Set("select","device_id,is_online,observed_at")
	statusFilter.Set("device_id","in.("+strings.Join(ids,",")+")")
	statusFilter.Set("user_id","eq."+userID)
	statusFilter.Set("order","observed_at.desc")
	var statuses []statusRow
	if err:=s.get(ctx,"/rest/v1/device_status?"+statusFilter.Encode(),&statuses); err!=nil { return nil,err }
	latest:=make(map[string]statusRow,len(statuses))
	for _,st:=range statuses { if _,exists:=latest[st.DeviceID]; !exists { latest[st.DeviceID]=st } }
	for i:=range out { if st,ok:=latest[out[i].ID]; ok { out[i].Online=st.Online; t:=st.ObservedAt; out[i].StatusObservedAt=&t } }
	return out,nil
}

func (s *Service) get(ctx context.Context,path string,out any) error {
	req,err:=http.NewRequestWithContext(ctx,http.MethodGet,s.baseURL+path,nil); if err!=nil{return err}
	req.Header.Set("apikey",s.serviceKey); req.Header.Set("Authorization","Bearer "+s.serviceKey); req.Header.Set("Accept","application/json")
	resp,err:=s.client.Do(req); if err!=nil{return fmt.Errorf("query device inventory: %w",err)}; defer resp.Body.Close()
	raw,err:=io.ReadAll(io.LimitReader(resp.Body,2<<20)); if err!=nil{return err}
	if resp.StatusCode<200 || resp.StatusCode>=300 { return fmt.Errorf("device inventory query failed (%d)",resp.StatusCode) }
	if err:=json.Unmarshal(raw,out); err!=nil{return errors.New("invalid device inventory response")}
	return nil
}
