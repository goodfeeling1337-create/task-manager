package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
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

type CreateTaskResponse struct {
	Status string `json:"status"`
	ID     int    `json:"id"`
}

func (h *Handler) InitRoutes() {
	http.HandleFunc("GET /health", h.HealthCheck)
	http.HandleFunc("POST /sign-up", h.SignUp)
	http.HandleFunc("POST /sign-in", h.SignIn)
	http.HandleFunc("GET /me", h.Me)
	http.HandleFunc("GET /tasks", h.ListTasks)
	http.HandleFunc("POST /tasks", h.CreateTask)
	http.HandleFunc("GET /tasks/{id}", h.GetTaskByID)
	http.HandleFunc("DELETE /tasks/{id}", h.DeleteTask)
	http.HandleFunc("PATCH /tasks/{id}", h.UpdateTask)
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

func (h *Handler) GetUserIDFromToken(r *http.Request) (int, error) {
	token := r.Header.Get("Authorization")
	token = strings.TrimSpace(token)
	if token == "" {
		return 0, errors.New("Empty Token")
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(token, prefix) {
		return 0, errors.New("invalid authorization header")
	}
	token = strings.TrimSpace(strings.TrimPrefix(token, prefix))
	if token == "" {
		return 0, errors.New("empty token")
	}

	userID, err := auth.CheckToken(token, h.jwtSecret)
	return userID, err

}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	var response StatusResponse
	response.Status = "OK"

	if r.Method != "GET" {
		http.Error(w, "Неверный метод", http.StatusMethodNotAllowed)
		return
	}

	_, err := h.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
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

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {

	userID, err := h.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	tasks, err := repository.GetTaskByUserID(h.db, userID)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	jsonData, err := json.Marshal(tasks)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Title string `json:"title"`
	}

	var responseTask CreateTaskResponse
	responseTask.Status = "OK"
	var input req

	userID, err := h.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	title := strings.TrimSpace(input.Title)

	if title == "" {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	responseTask.ID, err = repository.CreateTask(h.db, userID, title)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	jsonData, err := json.Marshal(responseTask)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonData)
}

func (h *Handler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	userID, err := h.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	idStr := r.PathValue("id")
	taskID, err := strconv.Atoi(idStr)
	if err != nil || taskID <= 0 {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	taskInfo, err := repository.GetTaskByID(h.db, taskID, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		} else {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
	jsonData, err := json.Marshal(taskInfo)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID, err := h.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := r.PathValue("id")
	taskID, err := strconv.Atoi(idStr)
	if err != nil || taskID <= 0 {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	err = repository.DeleteTask(h.db, taskID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	var patch repository.TaskPatch
	userID, err := h.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := r.PathValue("id")
	taskID, err := strconv.Atoi(idStr)
	if err != nil || taskID <= 0 {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	err = json.NewDecoder(r.Body).Decode(&patch)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	taskInfo, err := repository.UpdateTask(h.db, taskID, userID, patch)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNothingToUpdate):
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		case errors.Is(err, repository.ErrTaskNotFound):
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	jsonData, err := json.Marshal(taskInfo)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
