package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/coderhoper/sentinel/backend/internal/auth"
	"github.com/coderhoper/sentinel/backend/internal/inventory"
	"github.com/coderhoper/sentinel/backend/internal/heartbeat"
	"github.com/coderhoper/sentinel/backend/internal/pairing"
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

	var inventoryStore *inventory.Store
	if projectURL != "" && os.Getenv("SUPABASE_SERVICE_ROLE_KEY") != "" {
		store, err := inventory.NewStore(projectURL, os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
		if err != nil { log.Fatalf("invalid inventory configuration: %v", err) }
		inventoryStore = store
	} else { log.Print("Device inventory disabled: configure SUPABASE_SERVICE_ROLE_KEY on the server") }

	var heartbeatHandler *heartbeat.Handler
	if projectURL != "" && os.Getenv("SUPABASE_SERVICE_ROLE_KEY") != "" {
		store, err := heartbeat.NewStore(projectURL, os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
		if err != nil { log.Fatalf("invalid heartbeat configuration: %v", err) }
		heartbeatHandler = heartbeat.NewHandler(store)
	} else { log.Print("Device heartbeat disabled: configure SUPABASE_SERVICE_ROLE_KEY on the server") }

	var pairHandler *pairing.Handler
	if projectURL!="" && os.Getenv("SUPABASE_SERVICE_ROLE_KEY")!="" {
		store,err:=pairing.NewService(projectURL,os.Getenv("SUPABASE_SERVICE_ROLE_KEY")); if err!=nil { log.Fatalf("invalid pairing configuration: %v",err) }; pairHandler=pairing.NewHandler(store)
	} else { log.Print("Pairing disabled: configure SUPABASE_SERVICE_ROLE_KEY on the server") }

	mux:=http.NewServeMux()
	mux.Handle("POST /v1/agent/heartbeat", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { if heartbeatHandler == nil { writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"device heartbeat is not configured"}); return }; heartbeatHandler.ServeHTTP(w,r) }))
	mux.HandleFunc("GET /healthz",func(w http.ResponseWriter,r *http.Request){ writeJSON(w,http.StatusOK,healthResponse{Status:"ok",Name:"sentinel-api",Time:time.Now().UTC().Format(time.RFC3339)}) })
	mux.HandleFunc("POST /v1/pairing/sessions",func(w http.ResponseWriter,r *http.Request){ if pairHandler==nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"pairing is not configured"}); return }; pairHandler.Start(w,r) })
	mux.HandleFunc("POST /v1/pairing/sessions/{id}/claim",func(w http.ResponseWriter,r *http.Request){ if pairHandler==nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"pairing is not configured"}); return }; pairHandler.Claim(w,r) })
	mux.Handle("POST /v1/pairing/sessions/{id}/approve",auth.Middleware(verifier,http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ if pairHandler==nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"error":"pairing is not configured"}); return }; pairHandler.Approve(w,r) })))
	mux.Handle("GET /v1/me",auth.Middleware(verifier,http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ user,ok:=auth.UserFromContext(r.Context()); if !ok { writeJSON(w,http.StatusInternalServerError,map[string]string{"error":"authenticated identity missing"}); return }; writeJSON(w,http.StatusOK,user) })))
	mux.Handle("GET /v1/devices", auth.Middleware(verifier, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if inventoryStore == nil { writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error":"device inventory is not configured"}); return }
		user, ok := auth.UserFromContext(r.Context())
		if !ok { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"authenticated identity missing"}); return }
		devices, err := inventoryStore.ListDevices(r.Context(), user.ID)
		if err != nil { log.Printf("device inventory query failed: %v", err); writeJSON(w, http.StatusBadGateway, map[string]string{"error":"could not load device inventory"}); return }
		writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
	})))

	server:=&http.Server{Addr:addr,Handler:securityHeaders(cors(mux)),ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:15*time.Second,IdleTimeout:60*time.Second}
	log.Printf("Sentinel API listening on %s",addr)
	if err:=server.ListenAndServe(); err!=nil && err!=http.ErrServerClosed { log.Fatal(err) }
}
func envOr(key,fallback string) string { if v:=os.Getenv(key); v!="" { return v }; return fallback }
func writeJSON(w http.ResponseWriter,status int,value any) { w.Header().Set("Content-Type","application/json"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(value) }
func securityHeaders(next http.Handler) http.Handler { return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ w.Header().Set("X-Content-Type-Options","nosniff"); w.Header().Set("Cache-Control","no-store"); next.ServeHTTP(w,r) }) }

// cors allows only the deployed SENTINEL dashboard origins. No wildcard origins or cookies are used.
func cors(next http.Handler) http.Handler {
	allowed := map[string]bool{
		"https://sentinel-dashboard-1gj8qdpss-danielkiarie013n-2879.vercel.app": true,
		"https://sentinel-dashboard-git-feat-classi-cff2cd-danielkiarie013n-2879.vercel.app": true,
		"http://localhost:8000": true,
		"http://127.0.0.1:8000": true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		if allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, apikey")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			if !allowed[origin] {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
