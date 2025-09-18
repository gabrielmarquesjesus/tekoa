package main

import (
	"log"
	"net/http"

	"tekoa/internal/person"
	"tekoa/internal/shared"
)

func main() {
	shared.LoadEnv()
	db, err := shared.ConnectDB()
	if err != nil {
		log.Fatalf("DB connection error: %v", err)
	}
	if err := shared.RunMigrations(db); err != nil {
		log.Fatalf("Migration error: %v", err)
	}

	mux := http.NewServeMux()

	person.RegisterRoutes(mux, db)

	addr := shared.GetServerAddr()
	// CORS middleware
	corsHandler := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowedOrigins := map[string]bool{
				"http://localhost:5173":     true,
				"http://192.168.93.83:5173": true,
				"http://172.18.0.1:5173":    true,
				"http://172.17.0.1:5173":    true,
			}
			origin := r.Header.Get("Origin")
			if allowedOrigins[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			h.ServeHTTP(w, r)
		})
	}
	log.Printf("Server running at %s", addr)
	if err := http.ListenAndServe(addr, corsHandler(mux)); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
