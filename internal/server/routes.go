// Package server is a controllr for all of the api
package server

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"

	"todo_api/internal/util"
	"todo_api/web"

	_ "github.com/joho/godotenv/autoload"
)

func (s *Server) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("/", s.homeHandler)
	// Add this where you define your server's routes/endpoints
	subFS, err := fs.Sub(web.StaticFS, "static")
	if err != nil {
		panic(fmt.Errorf("failed to create static sub-filesystem: %w", err))
	}
	fileServer := http.FileServer(http.FS(subFS))
	// This strips the "/static" prefix from the request URL and looks up the file inside "web/static"
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))
	mux.HandleFunc("/api/v1", s.APIDocs)
	mux.HandleFunc("/api/v1/details", s.RouteDetails)
	mux.HandleFunc("/api/v1/health", s.healthHandler)
	mux.HandleFunc("POST /api/v1/login", s.Login)
	mux.HandleFunc("POST /api/v1/register", s.Register)

	// Authorization routes
	addTodo := http.HandlerFunc(s.CreateTodo)
	listTodos := http.HandlerFunc(s.ListTodos)
	logout := http.HandlerFunc(s.Logout)
	updateTodo := http.HandlerFunc(s.UpdateTodo)
	patchTodo := http.HandlerFunc(s.PatchTodo)
	deleteTodo := http.HandlerFunc(s.DeleteTodo)
	mux.Handle("POST /api/v1/todos", s.AuthMiddleware(addTodo))
	mux.Handle("GET /api/v1/todos", s.AuthMiddleware(listTodos))
	mux.Handle("PUT /api/v1/todos/{id}", s.AuthMiddleware(updateTodo))
	mux.Handle("PATCH /api/v1/todos/{id}", s.AuthMiddleware(patchTodo))
	mux.Handle("DELETE /api/v1/todos/{id}", s.AuthMiddleware(deleteTodo))
	mux.Handle("POST /api/v1/logout", s.AuthMiddleware(logout))

	// Wrap the mux with CORS and Logger middleware
	return s.LoggerMiddleware(s.corsMiddleware(mux))
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowedOrigin := os.Getenv("ALLOWED_ORIGIN")
		if allowedOrigin == "" {
			allowedOrigin = "*"
		}
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin) // Replace "*" with specific origins if needed
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-CSRF-Token")
		w.Header().Set("Access-Control-Allow-Credentials", "false") // Set to "true" if credentials are required

		// Handle preflight OPTIONS requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Proceed with the next handler
		next.ServeHTTP(w, r)
	})
}

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" || r.Method != http.MethodGet {
		util.WriteJSON(w, http.StatusNotFound, "404 Not Found :(", nil)
		return
	}
	data := map[string]string{"greeting": "Welcome to TODO API, if you want the API DOCS change the end of URL to /api/v1"}
	util.WriteJSON(w, http.StatusOK, "Welcome data retrieved successfully", data)
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	dbHealth := s.db.Health(r.Context())

	if dbHealth["status"] != "up" {
		util.WriteJSON(w, http.StatusServiceUnavailable, "Database connection unhealthy", nil)
		return
	}

	util.WriteJSON(w, http.StatusOK, "System health data fatched successfully", dbHealth)
}
