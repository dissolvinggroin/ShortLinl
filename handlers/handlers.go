package handlers

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"shortlink/models"
	"shortlink/storage"
	"strconv"
	"strings"
	"time"
)

type API struct {
	Store *storage.Storage
}

func NewAPI(store *storage.Storage) *API {
	return &API{Store: store}
}

func (a *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/users", a.corsMiddleware(a.handleUsers))
	mux.HandleFunc("/api/users/", a.corsMiddleware(a.handleUserByID))
	mux.HandleFunc("/api/links", a.corsMiddleware(a.handleLinks))
	mux.HandleFunc("/api/links/", a.corsMiddleware(a.handleLinkByID))
	mux.HandleFunc("/api/tags", a.corsMiddleware(a.handleTags))
	mux.HandleFunc("/api/tags/", a.corsMiddleware(a.handleTagByID))
	mux.HandleFunc("/api/clicks", a.corsMiddleware(a.handleClicks))
}

func (a *API) corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func parseID(path, prefix string) (int, error) {
	idStr := strings.TrimPrefix(path, prefix)
	idStr = strings.TrimSuffix(idStr, "/")
	return strconv.Atoi(idStr)
}

// ==================== USERS ====================

func (a *API) handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.Store.Users)
	case http.MethodPost:
		var input struct {
			Username string `json:"username"`
			Email    string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(input.Username) == "" {
			http.Error(w, "username is required", http.StatusBadRequest)
			return
		}
		user := models.User{
			ID:        a.Store.NextUserID(),
			Username:  input.Username,
			Email:     input.Email,
			CreatedAt: time.Now(),
		}
		a.Store.AddUser(user)
		writeJSON(w, http.StatusCreated, user)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *API) handleUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/api/users/")
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		user := a.Store.GetUserByID(id)
		if user == nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, user)
	case http.MethodPut:
		var input struct {
			Username string `json:"username"`
			Email    string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if a.Store.UpdateUser(id, input.Username, input.Email) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
		} else {
			http.Error(w, "Not found", http.StatusNotFound)
		}
	case http.MethodDelete:
		if a.Store.DeleteUser(id) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		} else {
			http.Error(w, "Not found", http.StatusNotFound)
		}
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// ==================== LINKS ====================

func (a *API) handleLinks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.Store.Links)
	case http.MethodPost:
		var input struct {
			OriginalURL string `json:"original_url"`
			ShortCode   string `json:"short_code"`
			UserID      int    `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(input.OriginalURL) == "" {
			http.Error(w, "original_url is required", http.StatusBadRequest)
			return
		}
		if input.ShortCode == "" {
			var err error
			input.ShortCode, err = generateCode(a.Store)
			if err != nil {
				http.Error(w, "failed to generate code", http.StatusInternalServerError)
				return
			}
		}
		link := models.Link{
			ID:          a.Store.NextLinkID(),
			ShortCode:   input.ShortCode,
			OriginalURL: input.OriginalURL,
			UserID:      input.UserID,
			CreatedAt:   time.Now(),
		}
		a.Store.AddLink(link)
		writeJSON(w, http.StatusCreated, link)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *API) handleLinkByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/api/links/")
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		link := a.Store.GetLinkByID(id)
		if link == nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, link)
	case http.MethodPut:
		var input struct {
			OriginalURL string `json:"original_url"`
			ShortCode   string `json:"short_code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if a.Store.UpdateLink(id, input.OriginalURL, input.ShortCode) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
		} else {
			http.Error(w, "Not found", http.StatusNotFound)
		}
	case http.MethodDelete:
		if a.Store.DeleteLink(id) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		} else {
			http.Error(w, "Not found", http.StatusNotFound)
		}
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// ==================== TAGS ====================

func (a *API) handleTags(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		linkIDStr := r.URL.Query().Get("link_id")
		if linkIDStr != "" {
			linkID, err := strconv.Atoi(linkIDStr)
			if err != nil {
				http.Error(w, "invalid link_id", http.StatusBadRequest)
				return
			}
			writeJSON(w, http.StatusOK, a.Store.GetTagsByLinkID(linkID))
		} else {
			writeJSON(w, http.StatusOK, a.Store.Tags)
		}
	case http.MethodPost:
		var input struct {
			Name   string `json:"name"`
			LinkID int    `json:"link_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		tag := models.Tag{
			ID:     a.Store.NextTagID(),
			Name:   input.Name,
			LinkID: input.LinkID,
		}
		a.Store.AddTag(tag)
		writeJSON(w, http.StatusCreated, tag)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *API) handleTagByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/api/tags/")
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodDelete:
		if a.Store.DeleteTag(id) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		} else {
			http.Error(w, "Not found", http.StatusNotFound)
		}
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// ==================== CLICKS ====================

func (a *API) handleClicks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		linkIDStr := r.URL.Query().Get("link_id")
		if linkIDStr == "" {
			writeJSON(w, http.StatusOK, a.Store.Clicks)
			return
		}
		linkID, err := strconv.Atoi(linkIDStr)
		if err != nil {
			http.Error(w, "invalid link_id", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, a.Store.GetClicksByLinkID(linkID))
	case http.MethodPost:
		var input struct {
			LinkID    int    `json:"link_id"`
			IPAddress string `json:"ip_address"`
			UserAgent string `json:"user_agent"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		click := models.Click{
			ID:        a.Store.NextClickID(),
			LinkID:    input.LinkID,
			Timestamp: time.Now(),
			IPAddress: input.IPAddress,
			UserAgent: input.UserAgent,
		}
		a.Store.AddClick(click)
		writeJSON(w, http.StatusCreated, click)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func generateCode(store *storage.Storage) (string, error) {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	buf := make([]byte, 6)
	for attempts := 0; attempts < 10; attempts++ {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		code := make([]byte, 6)
		for i, b := range buf {
			code[i] = chars[int(b)%len(chars)]
		}
		s := string(code)
		if store.GetLinkByShortCode(s) == nil {
			return s, nil
		}
	}
	return "", fmt.Errorf("failed to generate unique code after 10 attempts")
}

func StartServer(store *storage.Storage, port int) {
	api := NewAPI(store)
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("HTTP сервер запущен на http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Printf("Ошибка сервера: %v\n", err)
	}
}
