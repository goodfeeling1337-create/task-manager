package handler

import (
	"encoding/json"
	"net/http"
	"task-manager/internal/auth"
	"task-manager/internal/model"
	"task-manager/internal/repository"

	"github.com/jackc/pgx/v5"
)

type CodeAnswer struct {
	Status string `json:"status"`
}

type SignUpUser struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Handler struct {
	db *pgx.Conn
}

func NewHandler(db *pgx.Conn) *Handler {
	return &Handler{
		db: db,
	}
}

func (h *Handler) InitRoutes() {
	http.HandleFunc("/health", h.HealthCheck)
	http.HandleFunc("/sign-up", h.SignUp)

}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	var code CodeAnswer
	code.Status = "ok"

	if r.Method != "GET" {
		http.Error(w, "Неверный метод", http.StatusMethodNotAllowed)
		return
	}

	jsonData, err := json.Marshal(code)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)

}

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var user SignUpUser
	var responseStatus CodeAnswer
	responseStatus.Status = "user created"

	if r.Method != "POST" {
		http.Error(w, "Неверный метод", http.StatusMethodNotAllowed)
		return
	}

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	if user.Email == "" || user.Password == "" {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	hashedPassword, err := auth.HashPassword(user.Password)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	newUser := model.User{
		Email:        user.Email,
		PasswordHash: hashedPassword,
	}

	err = repository.CreateUser(h.db, newUser)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	jsonData, err := json.Marshal(responseStatus)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonData)

}
