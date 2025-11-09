package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tgcbot/moderator"

	"go.uber.org/zap"
)

type Server struct {
	mod          *moderator.Moderator
	logger       *zap.Logger
	botToken     string
	apiPort      string
	initDataAuth bool
}

type UpdateNewsRequest struct {
	Text  string `json:"text"`
	Image string `json:"image,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type AuthResponse struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
}

func NewServer(mod *moderator.Moderator, logger *zap.Logger, botToken string, apiPort string) *Server {
	return &Server{
		mod:          mod,
		logger:       logger,
		botToken:     botToken,
		apiPort:      apiPort,
		initDataAuth: true,
	}
}

func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()

	// CORS middleware
	corsMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}

	// Auth middleware
	authMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			userID, isAdmin, err := s.authenticate(r)
			if err != nil {
				s.sendError(w, http.StatusUnauthorized, err.Error())
				return
			}

			// Сохраняем данные пользователя в контекст запроса
			ctx := context.WithValue(r.Context(), "userID", userID)
			ctx = context.WithValue(ctx, "isAdmin", isAdmin)
			next(w, r.WithContext(ctx))
		}
	}

	// Routes
	mux.HandleFunc("/api/auth", authMiddleware(s.handleAuth))
	mux.HandleFunc("/api/news", authMiddleware(s.handleNews))
	mux.HandleFunc("/api/news/", authMiddleware(s.handleNewsByID))
	mux.HandleFunc("/api/news/sort", authMiddleware(s.handleNewsSort))

	handler := corsMiddleware(mux)

	server := &http.Server{
		Addr:    ":" + s.apiPort,
		Handler: handler,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(shutdownCtx)
	}()

	s.logger.Info("Starting API server", zap.String("port", s.apiPort))
	return server.ListenAndServe()
}

func (s *Server) authenticate(r *http.Request) (int64, bool, error) {
	if !s.initDataAuth {
		// Для разработки можно отключить проверку
		return 0, true, nil
	}

	initData := r.Header.Get("X-Telegram-Init-Data")
	if initData == "" {
		initData = r.URL.Query().Get("_auth")
	}

	if initData == "" {
		return 0, false, fmt.Errorf("missing init data")
	}

	userID, _, err := s.validateInitData(initData)
	if err != nil {
		return 0, false, err
	}

	isAdmin := s.mod.IsAdmin(userID)
	if !s.mod.IsAllowed(userID) {
		return 0, false, fmt.Errorf("user not allowed")
	}

	return userID, isAdmin, nil
}

func (s *Server) validateInitData(initData string) (int64, string, error) {
	// Парсим initData
	params := make(map[string]string)
	pairs := strings.Split(initData, "&")
	var hash string
	var userData string

	for _, pair := range pairs {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		value := parts[1]

		if key == "hash" {
			hash = value
		} else if key == "user" {
			userData = value
		} else {
			params[key] = value
		}
	}

	if hash == "" {
		return 0, "", fmt.Errorf("hash missing")
	}

	// Создаем secret key
	secretKey := hmac.New(sha256.New, []byte("WebAppData"))
	secretKey.Write([]byte(s.botToken))

	// Проверяем подпись
	dataCheckString := strings.ReplaceAll(initData, "&hash="+hash, "")
	dataCheckArr := []string{}

	for _, pair := range strings.Split(dataCheckString, "&") {
		if strings.Contains(pair, "hash=") {
			continue
		}
		dataCheckArr = append(dataCheckArr, pair)
	}
	dataCheckString = strings.Join(dataCheckArr, "\n")

	calculatedHash := hex.EncodeToString(
		hmac.New(sha256.New, secretKey.Sum(nil)).Sum([]byte(dataCheckString)),
	)

	if calculatedHash != hash {
		return 0, "", fmt.Errorf("invalid hash")
	}

	// Парсим user данные
	if userData == "" {
		return 0, "", fmt.Errorf("user data missing")
	}

	var user struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}

	decoded, err := hex.DecodeString(userData)
	if err != nil {
		// Попробуем как обычную строку
		if err := json.Unmarshal([]byte(userData), &user); err != nil {
			return 0, "", fmt.Errorf("failed to parse user data")
		}
	} else {
		if err := json.Unmarshal(decoded, &user); err != nil {
			return 0, "", fmt.Errorf("failed to parse user data")
		}
	}

	return user.ID, user.Username, nil
}

func (s *Server) handleAuth(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int64)
	isAdmin := r.Context().Value("isAdmin").(bool)

	resp := AuthResponse{
		UserID:  userID,
		IsAdmin: isAdmin,
	}

	s.sendJSON(w, http.StatusOK, resp)
}

func (s *Server) handleNews(w http.ResponseWriter, r *http.Request) {
	isAdmin := r.Context().Value("isAdmin").(bool)

	if !isAdmin {
		s.sendError(w, http.StatusForbidden, "admin access required")
		return
	}

	switch r.Method {
	case "GET":
		news := s.mod.GetAllNews()
		s.sendJSON(w, http.StatusOK, news)
	case "POST":
		var req UpdateNewsRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			s.sendError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if req.Text == "" {
			s.sendError(w, http.StatusBadRequest, "text is required")
			return
		}

		s.mod.Submit(req.Text, req.Image)
		s.sendJSON(w, http.StatusCreated, map[string]string{"message": "news created"})
	default:
		s.sendError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleNewsByID(w http.ResponseWriter, r *http.Request) {
	isAdmin := r.Context().Value("isAdmin").(bool)

	if !isAdmin {
		s.sendError(w, http.StatusForbidden, "admin access required")
		return
	}

	// Извлекаем ID из пути /api/news/123
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		s.sendError(w, http.StatusBadRequest, "invalid news ID")
		return
	}

	id, err := strconv.Atoi(pathParts[3])
	if err != nil {
		s.sendError(w, http.StatusBadRequest, "invalid news ID")
		return
	}

	switch r.Method {
	case "GET":
		news := s.mod.GetNewsByID(id)
		if news == nil {
			s.sendError(w, http.StatusNotFound, "news not found")
			return
		}
		s.sendJSON(w, http.StatusOK, news)
	case "PUT":
		var req UpdateNewsRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			s.sendError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if req.Text == "" {
			s.sendError(w, http.StatusBadRequest, "text is required")
			return
		}

		if !s.mod.UpdateNews(id, req.Text, req.Image) {
			s.sendError(w, http.StatusNotFound, "news not found")
			return
		}

		s.sendJSON(w, http.StatusOK, map[string]string{"message": "news updated"})
	case "DELETE":
		if !s.mod.DeleteNews(id) {
			s.sendError(w, http.StatusNotFound, "news not found")
			return
		}

		s.sendJSON(w, http.StatusOK, map[string]string{"message": "news deleted"})
	case "POST":
		// Специальные действия: approve, reject
		var req struct {
			Action string `json:"action"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			s.sendError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		switch req.Action {
		case "approve":
			if !s.mod.ApproveNews(id) {
				s.sendError(w, http.StatusNotFound, "news not found")
				return
			}
			s.sendJSON(w, http.StatusOK, map[string]string{"message": "news approved"})
		case "reject":
			if !s.mod.RejectNews(id) {
				s.sendError(w, http.StatusNotFound, "news not found")
				return
			}
			s.sendJSON(w, http.StatusOK, map[string]string{"message": "news rejected"})
		default:
			s.sendError(w, http.StatusBadRequest, "invalid action")
		}
	default:
		s.sendError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleNewsSort(w http.ResponseWriter, r *http.Request) {
	isAdmin := r.Context().Value("isAdmin").(bool)

	if !isAdmin {
		s.sendError(w, http.StatusForbidden, "admin access required")
		return
	}

	if r.Method != "GET" {
		s.sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	sortBy := r.URL.Query().Get("sortBy") // date, status, id
	order := r.URL.Query().Get("order")   // asc, desc

	news := s.mod.GetAllNews()

	// Простая сортировка
	switch sortBy {
	case "date":
		if order == "desc" {
			// Сортировка по дате (убывание)
			for i := 0; i < len(news)-1; i++ {
				for j := i + 1; j < len(news); j++ {
					if news[i].CreatedAt.Before(news[j].CreatedAt) {
						news[i], news[j] = news[j], news[i]
					}
				}
			}
		} else {
			// Сортировка по дате (возрастание)
			for i := 0; i < len(news)-1; i++ {
				for j := i + 1; j < len(news); j++ {
					if news[i].CreatedAt.After(news[j].CreatedAt) {
						news[i], news[j] = news[j], news[i]
					}
				}
			}
		}
	case "status":
		// Сортировка по статусу
		statusOrder := map[string]int{"pending": 0, "approved": 1, "rejected": 2}
		for i := 0; i < len(news)-1; i++ {
			for j := i + 1; j < len(news); j++ {
				if order == "desc" {
					if statusOrder[news[i].Status] < statusOrder[news[j].Status] {
						news[i], news[j] = news[j], news[i]
					}
				} else {
					if statusOrder[news[i].Status] > statusOrder[news[j].Status] {
						news[i], news[j] = news[j], news[i]
					}
				}
			}
		}
	case "id":
		// Сортировка по ID
		for i := 0; i < len(news)-1; i++ {
			for j := i + 1; j < len(news); j++ {
				if order == "desc" {
					if news[i].ID < news[j].ID {
						news[i], news[j] = news[j], news[i]
					}
				} else {
					if news[i].ID > news[j].ID {
						news[i], news[j] = news[j], news[i]
					}
				}
			}
		}
	}

	s.sendJSON(w, http.StatusOK, news)
}

func (s *Server) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (s *Server) sendError(w http.ResponseWriter, status int, message string) {
	s.sendJSON(w, status, ErrorResponse{Error: message})
}
