package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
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

func generateShortID() string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	rand.Seed(time.Now().UnixNano())
	result := make([]byte, 6)
	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}
	return string(result)
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func encodeHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	w.Header().Set("Content-Type", "application/json")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"Bad request"}`, http.StatusBadRequest)
		return
	}

	var req EncodeRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	shortID := generateShortID()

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
	rand.Seed(time.Now().UnixNano())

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
