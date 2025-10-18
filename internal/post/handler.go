package post

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"tekoa/internal/shared/logger"
	"time"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}
func (h *Handler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	content := r.FormValue("content")
	category, err := strconv.ParseInt(r.FormValue("category"), 10, 16)
	if err != nil {
		logger.Logger.Error("Error converting category to int16:", err)
		return
	}
	creatorID, err := strconv.ParseInt(r.FormValue("creator_id"), 10, 64)
	if err != nil {
		logger.Logger.Error("Error converting creator_id to int64:", err)
		return
	}

	post := &Post{
		Content:    content,
		Category:   Category(category),
		CreatorID:  creatorID,
		CreateTime: time.Now(),
	}

	if err := h.service.Create(post); err != nil {
		logger.Logger.Error("Error creating person:", err)
		http.Error(w, "error creating person", http.StatusInternalServerError)
		return
	}

	imageFile, header, err := r.FormFile("image")
	if err != nil {
		logger.Logger.Error("Error retrieving image file:", err)
	} else if imageFile != nil {
		err = h.service.UploadImage(post.ID, imageFile, header)
		if err != nil {
			logger.Logger.Error("Error to upload image file:", err)
			http.Error(w, "Error to upload image file:", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "post created successfully"})
}

func (h *Handler) ServeImageHandler(w http.ResponseWriter, r *http.Request) {
	filePath := r.URL.Query().Get("filepath")
	if filePath == "" {
		logger.Logger.Error("filePath is required")
		http.Error(w, "filePath is required", http.StatusBadRequest)
	}

	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			logger.Logger.Error("File not found:", "error", err)
			http.Error(w, "File not found", http.StatusNotFound)
		} else {
			logger.Logger.Error("Error opening file:", "error", err)
			http.Error(w, "Unable to open file", http.StatusInternalServerError)
		}
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(file.Name()))
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)

	if _, err := io.Copy(w, file); err != nil {
		logger.Logger.Error("Error serving file:", "error", err)
		http.Error(w, "Error serving file", http.StatusInternalServerError)
	}
}

func (h *Handler) GetAllSimpleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	posts, err := h.service.GetAllSimple()
	if err != nil {
		logger.Logger.Error("Error getting posts:", "error", err)
		http.Error(w, "error getting posts", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}
