package handlers

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/imerone/urlshortbackend/models"
	"github.com/imerone/urlshortbackend/storage"
)

type Handler struct {
	store *storage.Store
}

func NewHandler(store *storage.Store) *Handler {
	return &Handler{store: store}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func generateCode() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())
	code := make([]byte, 6)
	for i := range code {
		code[i] = chars[rand.Intn(len(chars))]
	}
	return string(code)
}

// POST /api/shorten
func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req struct {
		OriginalURL string `json:"original_url"`
		ShortCode   string `json:"short_code"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OriginalURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	code := req.ShortCode
	if code == "" {
		code = generateCode()
	}

	// Check if code already taken
	if _, exists := h.store.GetByCode(code); exists {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "slug already taken, choose another"})
		return
	}

	url := &models.URL{
		OriginalURL: req.OriginalURL,
		ShortCode:   code,
		CreatedAt:   time.Now(),
	}

	h.store.Add(url)

	writeJSON(w, http.StatusCreated, map[string]string{
		"short_url":  "http://localhost:8080/" + url.ShortCode,
		"short_code": url.ShortCode,
	})
}

// GET /api/urls
func (h *Handler) ListURLs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	urls := h.store.GetAll()
	if urls == nil {
		urls = []*models.URL{}
	}

	writeJSON(w, http.StatusOK, urls)
}

// GET /api/urls/{id}
func (h *Handler) GetURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/urls/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	url, ok := h.store.GetByID(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	writeJSON(w, http.StatusOK, url)
}

// DELETE /api/urls/{id}
func (h *Handler) DeleteURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/urls/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	ok := h.store.Delete(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

// GET /{shortCode} - redirect
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/")

	url, ok := h.store.GetByCode(code)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "short URL not found"})
		return
	}

	h.store.IncrementClick(code)
	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}
