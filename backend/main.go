package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
)

type MemoryStore struct {
	urls map[string]string
	mu   sync.RWMutex
}

var store = &MemoryStore{
	urls: make(map[string]string),
}

type EncodeRequest struct {
	URL string `json:"url"`
}

type EncodeResponse struct {
	Short string `json:"short"`
}

func generateShortID() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func encodeHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	w.Header().Set("Content-Type", "application/json")

	var req EncodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	shortID, err := generateShortID()
	if err != nil {
		http.Error(w, `{"error":"Failed to generate ID"}`, http.StatusInternalServerError)
		return
	}

	store.mu.Lock()
	store.urls[shortID] = req.URL
	store.mu.Unlock()

	resp := EncodeResponse{
		Short: fmt.Sprintf("http://localhost:8080/decode/%s", shortID),
	}
	json.NewEncoder(w).Encode(resp)
}

func decodeHandler(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 || parts[1] != "decode" {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	shortID := parts[2]

	store.mu.RLock()
	longURL, exists := store.urls[shortID]
	store.mu.RUnlock()

	if !exists {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, longURL, http.StatusMovedPermanently)
}

func serveFrontend(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "index.html")
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("OPTIONS /encode", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /encode", encodeHandler)
	mux.HandleFunc("GET /decode/", decodeHandler)
	mux.HandleFunc("/", serveFrontend)

	log.Println("🚀 Server starting on :8080")
	log.Println("📱 Frontend: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
