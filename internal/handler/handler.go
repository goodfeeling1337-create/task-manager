package handler

import (
	"net/http"
)

func InitRoutes() {

	http.HandleFunc("/health", HealthCheck)

}

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
