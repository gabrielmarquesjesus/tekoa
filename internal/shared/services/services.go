package services

import (
	"tekoa/internal/person"
	"tekoa/internal/post"
	"tekoa/internal/shared/repositories"
)

type Services struct {
	PersonService *person.Service
	PostService   *post.Service
}

func NewServices(repositories *repositories.Repositories) *Services {
	personService := person.NewService(repositories.PersonRepo)
	postService := post.NewService(repositories.PostRepo)
	return &Services{
		PersonService: personService,
		PostService:   postService,
	}
}
