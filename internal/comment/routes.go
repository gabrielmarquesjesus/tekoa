package comment

import "net/http"

func (h *handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/comment", h.Create)
}
