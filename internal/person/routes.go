package person

import "net/http"

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/person/register", h.RegisterHandler)
	mux.HandleFunc("/api/person/login", h.LoginHandler)
}
