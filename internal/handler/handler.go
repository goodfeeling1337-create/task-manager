package handler

import (
	"encoding/json"
	"net/http"
	"task-manager/internal/auth"
	"task-manager/internal/model"
	"task-manager/internal/repository"

	"github.com/jackc/pgx/v5"
)

type StatusResponse struct {
	Status string `json:"status"`
}

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignInResponse struct {
	Token  string `json:"token"`
	Status string `json:"status"`
}

type Handler struct {
	db        *pgx.Conn
	jwtSecret string
}

func NewHandler(db *pgx.Conn, jwtSecret string) *Handler {
	return &Handler{
		db:        db,
		jwtSecret: jwtSecret,
	}
}

func (h *Handler) InitRoutes() {
	http.HandleFunc("/health", h.HealthCheck)
	http.HandleFunc("/sign-up", h.SignUp)
	http.HandleFunc("/sign-in", h.SignIn)

}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	var response StatusResponse
	response.Status = "ok"

	if r.Method != "GET" {
		http.Error(w, "Неверный метод", http.StatusMethodNotAllowed)
		return
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)

}

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var user AuthRequest
	var response StatusResponse
	response.Status = "user created"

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
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	jsonData, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonData)

}

func (h *Handler) SignIn(w http.ResponseWriter, r *http.Request) {
	var user AuthRequest
	var response SignInResponse
	response.Status = "login successful"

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

	dbUser, err := repository.GetUserByEmail(h.db, user.Email)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	err = auth.CheckPassword(user.Password, dbUser.PasswordHash)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	response.Token, err = auth.GenerateToken(dbUser.ID, h.jwtSecret)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
