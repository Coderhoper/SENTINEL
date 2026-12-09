package commands

import("encoding/json"
 "io";"net/http";"github.com/coderhoper/sentinel/backend/internal/auth")
type Handler struct{service *Service}
func NewHandler(s *Service)*Handler{return &Handler{service:s}}
func(h *Handler)Create(w http.ResponseWriter,r *http.Request){
 user,ok:=auth.UserFromContext(r.Context());if !ok{writeJSON(w,http.StatusUnauthorized,map[string]string{"error":"authentication required"});return}
 r.Body=http.MaxBytesReader(w,r.Body,16<<10);defer r.Body.Close();dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields();var in CreateInput
 if err:=dec.Decode(&in);err!=nil{writeJSON(w,http.StatusBadRequest,map[string]string{"error":"invalid request body"});return}
 var trailing any;if err:=dec.Decode(&trailing);err!=io.EOF{writeJSON(w,http.StatusBadRequest,map[string]string{"error":"request must contain one JSON object"});return}
 if pathID:=r.PathValue("id");pathID!="" && pathID!=in.DeviceID { writeJSON(w,http.StatusBadRequest,map[string]string{"error":"device_id does not match route"});return }
 result,err:=h.service.Create(r.Context(),user.ID,in);if err!=nil{writeJSON(w,http.StatusBadRequest,map[string]string{"error":err.Error()});return};writeJSON(w,http.StatusCreated,result)
}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");w.WriteHeader(status);_=json.NewEncoder(w).Encode(v)}
