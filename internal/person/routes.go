package person

import "net/http"

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/person/register", h.RegisterHandler)
	mux.HandleFunc("/person/login", h.LoginHandler)
}
