package devices

import (
	"encoding/json"
	"net/http"

	"github.com/coderhoper/sentinel/backend/internal/auth"
)

type Handler struct { service *Service }
func NewHandler(service *Service) *Handler { return &Handler{service:service} }

func writeError(w http.ResponseWriter,status int,message string) { w.Header().Set("Content-Type","application/json"); w.Header().Set("Cache-Control","no-store"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(map[string]string{"error":message}) }

func (h *Handler) List(w http.ResponseWriter,r *http.Request) {
	user,ok:=auth.UserFromContext(r.Context())
	if !ok { writeError(w,http.StatusUnauthorized,"authentication required"); return }
	result,err:=h.service.List(r.Context(),user.ID)
	if err!=nil { writeError(w,http.StatusBadGateway,"could not load device inventory"); return }
	w.Header().Set("Content-Type","application/json")
	w.Header().Set("Cache-Control","no-store")
	_ = json.NewEncoder(w).Encode(result)
}
