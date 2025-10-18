package person

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"tekoa/internal/shared/logger"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		logger.Logger.Error("Method not allowed", "method", r.Method)
		return
	}
	var req PersonRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Logger.Error("Invalid request body", "error", err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.Surname == "" || req.Email == "" || req.Password == "" || req.Birthday == "" {
		logger.Logger.Error("Missing required fields", "fields", []string{"name", "surname", "email", "password", "birthday"})
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	person, err := h.service.GetPersonByEmail(req.Email)
	if err != nil {
		logger.Logger.Error("Error getting person credentials", "error", err)
		if !strings.Contains(err.Error(), "no rows") {
			http.Error(w, "Error getting person credentials", http.StatusConflict)
			return
		}
	} else if person.Password != "" {
		logger.Logger.Error("Person already exists", "email", req.Email)
		http.Error(w, "person already exists", http.StatusConflict)
		return
	}

	hash, err := h.service.HashPassword(req.Password)
	if err != nil {
		logger.Logger.Error("Error encrypting password", "error", err)
		http.Error(w, "error encrypting password", http.StatusInternalServerError)
		return
	}

	p := &Person{
		Name:     req.Name,
		Surname:  req.Surname,
		Email:    req.Email,
		Password: hash,
		Birthday: req.Birthday,
		Status:   req.Status,
	}
	if err := h.service.Create(p); err != nil {
		logger.Logger.Error("Error creating person", "error", err)
		http.Error(w, "error creating person", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "person registered"})
}

func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed: "+r.Method, http.StatusMethodNotAllowed)
		return
	}
	var req PersonLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	person, err := h.service.GetPersonByEmail(req.Email)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	ok, err := h.service.VerifyPassword(person.Password, req.Password)
	if err != nil || !ok {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "login successful", "id": fmt.Sprint(person.ID)})
}
