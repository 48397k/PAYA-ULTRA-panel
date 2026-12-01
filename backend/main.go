
package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	cfg := LoadConfig()

	if cfg.AdminPassword == "" || len(cfg.AdminPassword) < 12 {
		log.Fatal("PAYA_ADMIN_PASSWORD must contain at least 12 characters")
	}

	if err := os.MkdirAll(cfg.DataDir, 0700); err != nil {
		log.Fatal(err)
	}

	db, err := OpenDatabase(cfg.DataDir)
	if err != nil {
		log.Fatal(err)
	}

	auth, err := NewAuth(cfg.AdminUser, cfg.AdminPassword)
	if err != nil {
		log.Fatal(err)
	}

	engine := &Engine{
		Config: cfg,
		DB: db,
	}

	api := &API{
		DB: db,
		Auth: auth,
		Engine: engine,
		Config: cfg,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/login", api.Login)

	mux.HandleFunc("POST /api/logout",
		api.requireAuth(api.Logout))

	mux.HandleFunc("GET /api/me",
		api.requireAuth(func(w http.ResponseWriter, r *http.Request) {
			jsonResponse(w, 200, map[string]bool{
				"authenticated": true,
			})
		}))

	mux.HandleFunc("/api/clients",
		api.requireAuth(api.Clients))

	mux.HandleFunc("DELETE /api/clients/{id}",
		api.requireAuth(api.DeleteClient))

	mux.HandleFunc("GET /api/stats",
		api.requireAuth(api.Stats))

	mux.HandleFunc("GET /api/engine/status",
		api.requireAuth(api.EngineStatus))

	mux.HandleFunc("POST /api/engine/apply",
		api.requireAuth(api.ApplyEngine))

	mux.HandleFunc("GET /api/subscription/{token}",
		SubscriptionHandler(db))

	mux.Handle("/", http.FileServer(http.Dir("./frontend")))

	go StartExpiryWorker(db, engine)

	server := &http.Server{
		Addr: cfg.Listen,
		Handler: securityHeaders(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Println("PAYA 3X-UI ULTRA started at", cfg.Listen)

	log.Fatal(server.ListenAndServe())
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}
