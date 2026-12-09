package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/coderhoper/sentinel/backend/internal/auth"
	"github.com/coderhoper/sentinel/backend/internal/pairing"
	"github.com/coderhoper/sentinel/backend/internal/phoneapproval"
)

type healthResponse struct {
	Status string `json:"status"`
	Name string `json:"name"`
	Time string `json:"time"`
}

func main() {
	addr:=envOr("HTTP_ADDR","127.0.0.1:8080")
	projectURL:=os.Getenv("SUPABASE_URL")
	apiKey:=os.Getenv("SUPABASE_ANON_KEY")
	if apiKey=="" { apiKey=os.Getenv("SUPABASE_PUBLISHABLE_KEY") }
	var verifier auth.Verifier
	if projectURL!="" && apiKey!="" {
		v,err:=auth.NewSupabaseVerifier(projectURL,apiKey); if err!=nil { log.Fatalf("invalid Supabase configuration: %v",err) }; verifier=v
	} else { log.Print("Supabase authentication is not configured; protected routes return 503") }

	var pairHandler *pairing.Handler
	var phoneHandler *phoneapproval.Handler
	if projectURL!="" && os.Getenv("SUPABASE_SERVICE_ROLE_KEY")!="" {
		store,err:=pairing.NewService(projectURL,os.Getenv("SUPABASE_SERVICE_ROLE_KEY")); if err!=nil { log.Fatalf("invalid pairing configuration: %v",err) }; pairHandler=pairing.NewHandler(store)
		phoneStore,err:=phoneapproval.NewService(projectURL,os.Getenv("SUPABASE_SERVICE_ROLE_KEY")); if err!=nil { log.Fatalf("invalid phone approval configuration: %v",err) }; phoneHandler=phoneapproval.NewHandler(phoneStore)
	} else { log.Print("Pairing disabled: configure SUPABASE_SERVICE_ROLE_KEY on the server") }

	mux:=http.NewServeMux()
	mux.HandleFunc("GET /healthz",func(w http.ResponseWriter,r *http.Request){ writeJSON(w,http.StatusOK,healthResponse{Status:"ok",Name:"sentinel-api",Time:time.Now().UTC().Format(time.RFC3339)}) })
	mux.HandleFunc("POST /v1/pairing/sessions",func(w http.ResponseWriter,r *http.Request){ if pairHandler==nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"pairing is not configured"}); return }; pairHandler.Start(w,r) })
	mux.HandleFunc("POST /v1/pairing/sessions/{id}/claim",func(w http.ResponseWriter,r *http.Request){ if pairHandler==nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"pairing is not configured"}); return }; pairHandler.Claim(w,r) })
	mux.Handle("POST /v1/phone-keys/register",auth.Middleware(verifier,http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ if phoneHandler==nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"phone approval is not configured"}); return }; phoneHandler.RegisterKey(w,r) })))
	mux.Handle("POST /v1/pairing/sessions/{id}/challenge",auth.Middleware(verifier,http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ if phoneHandler==nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"phone approval is not configured"}); return }; phoneHandler.CreateChallenge(w,r) })))
	mux.Handle("POST /v1/pairing/sessions/{id}/approve",auth.Middleware(verifier,http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ if phoneHandler==nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"phone approval is not configured"}); return }; phoneHandler.Approve(w,r) })))
	mux.Handle("GET /v1/me",auth.Middleware(verifier,http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ user,ok:=auth.UserFromContext(r.Context()); if !ok { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"authenticated identity missing"}); return }; writeJSON(w,http.StatusOK,user) })))

	server:=&http.Server{Addr:addr,Handler:securityHeaders(mux),ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:15*time.Second,IdleTimeout:60*time.Second}
	log.Printf("Sentinel API listening on %s",addr)
	if err:=server.ListenAndServe(); err!=nil && err!=http.ErrServerClosed { log.Fatal(err) }
}
func envOr(key,fallback string) string { if v:=os.Getenv(key); v!="" { return v }; return fallback }
func writeJSON(w http.ResponseWriter,status int,value any) { w.Header().Set("Content-Type","application/json"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(value) }
func securityHeaders(next http.Handler) http.Handler { return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ w.Header().Set("X-Content-Type-Options","nosniff"); w.Header().Set("Cache-Control","no-store"); next.ServeHTTP(w,r) }) }
