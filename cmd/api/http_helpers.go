package main

import (
	"encoding/json"
	// "fmt"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, err string) {
	_ = writeJSON(w, status, map[string]string{"error": err})
}
