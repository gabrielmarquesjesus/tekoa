package post

import "net/http"

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/post", h.CreateHandler)
	mux.HandleFunc("/api/post/image", h.ServeImageHandler)
	mux.HandleFunc("/api/posts/simple", h.GetAllSimpleHandler)
}
