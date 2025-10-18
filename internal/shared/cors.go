package shared

import (
	"net/http"
)

func ConfigCors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowedOrigins := map[string]bool{
			"https://localhost:5174":      true,
			"https://localhost:5173":      true,
			"https://192.168.93.83:5174":  true,
			"https://192.168.93.83:5173":  true,
			"https://192.168.18.124:5174": true,
			"https://192.168.18.124:5173": true,
			"https://192.168.18.63:5174":  true,
			"https://192.168.18.63:5173":  true,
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
		next.ServeHTTP(w, r)
	})
}
