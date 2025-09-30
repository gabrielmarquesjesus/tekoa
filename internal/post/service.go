package post

type Service struct {
	repository *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repository: repo,
	}
}

func (s *Service) Create(post *Post) error {
	return s.repository.Create(post)
}
