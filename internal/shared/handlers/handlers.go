package handlers

import (
	"net/http"
	"tekoa/internal/person"
	"tekoa/internal/post"
	"tekoa/internal/shared/services"
)

type Handlers struct {
	PersonHandler *person.Handler
	PostHandler   *post.Handler
}

func NewHandlers(services *services.Services, mux *http.ServeMux) *Handlers {
	personHandler := person.NewHandler(services.PersonService)
	postHandler := post.NewHandler(services.PostService)

	personHandler.RegisterRoutes(mux)
	postHandler.RegisterRoutes(mux)

	return &Handlers{
		PersonHandler: personHandler,
		PostHandler:   postHandler,
	}
}
