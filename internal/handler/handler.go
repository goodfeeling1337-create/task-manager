package handler

import (
	"net/http"
)

func CheckServer() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("OK")) })
}
