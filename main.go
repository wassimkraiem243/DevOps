package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
)

const port = ":8080"

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)

	logger.Info("server starting", "port", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
