package handler

import (
	"encoding/json"
	"net/http"
)

type CodeAnswer struct {
	Status string `json:"status"`
}

func InitRoutes() {

	http.HandleFunc("/health", HealthCheck)

}

func HealthCheck(w http.ResponseWriter, r *http.Request) {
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
