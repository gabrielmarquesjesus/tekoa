package repositories

import (
	"tekoa/internal/person"
	"tekoa/internal/post"
)

type Repositories struct {
	PersonRepo *person.Repository
	PostRepo   *post.Repository
}

func NewRepositories() *Repositories {
	personRepo := person.NewRepository()
	postRepo := post.NewRepository()

	return &Repositories{
		PersonRepo: personRepo,
		PostRepo:   postRepo,
	}
}
