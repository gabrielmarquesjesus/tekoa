package post

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"tekoa/internal/shared/logger"

	"github.com/google/uuid"
)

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

func (s *Service) CreateImagePost(imagePost *ImagePost) error {
	return s.repository.CreateImagePost(imagePost)
}

func (s *Service) GetAllSimple() ([]SimplePost, error) {
	return s.repository.GetAllSimplePost()
}

func (s *Service) UploadImage(postId int64, imageFile multipart.File, header *multipart.FileHeader) error {
	defer imageFile.Close()

	// Cria o diretório "uploads" se não existir
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		logger.Logger.Error("Error creating upload directory:", err)
		return err
	}

	// Gera um nome único para o arquivo
	filename := uuid.New().String() + filepath.Ext(header.Filename)
	filePath := filepath.Join(uploadDir, filename)

	// Cria e escreve o arquivo
	outFile, err := os.Create(filePath)
	if err != nil {
		logger.Logger.Error("Error creating file:", err)
		return err
	}
	defer outFile.Close()

	// Copia o conteúdo do arquivo enviado para o arquivo local
	if _, err := io.Copy(outFile, imageFile); err != nil {
		logger.Logger.Error("Error saving file:", err)
		return err
	}

	imagePost := &ImagePost{
		PostID: int64(postId),
		Path:   filePath,
	}
	fmt.Println(postId)
	err = s.CreateImagePost(imagePost)
	if err != nil {
		logger.Logger.Error("Error saving image post to database:", err)
	}

	return nil
}
