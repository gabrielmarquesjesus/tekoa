package person

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

type registerRequest struct {
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Birthday string `json:"birthday"`
	Status   int16  `json:"status"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("/person/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req registerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("invalid request body"))
			return
		}
		if req.Name == "" || req.Surname == "" || req.Email == "" || req.Password == "" || req.Birthday == "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("missing required fields"))
			return
		}
		hash, err := HashPassword(req.Password)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("error encrypting password"))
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
		if err := InsertPerson(db, p); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("error creating person"))
			return
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("person registered"))
	})

	mux.HandleFunc("/person/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("invalid request body"))
			return
		}
		storedHash, err := GetPersonPasswordByEmail(db, req.Email)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("invalid credentials"))
			return
		}
		ok, err := VerifyPassword(storedHash, req.Password)
		if err != nil || !ok {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("invalid credentials"))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("login successful"))
	})
}
