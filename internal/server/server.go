package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"todo_api/internal/database"
	"todo_api/internal/util"
)

type DBService interface {
	CreateUser(ctx context.Context, name, email, password string) (id string, createdAt time.Time, err error)
	GetUserByEmail(ctx context.Context, email string) (util.User, error)
	CreateTodo(ctx context.Context, itle, description, userID string, isCompleted bool) (id string, createdAt time.Time, err error)
	Close() error
	Health(ctx context.Context) map[string]string
	GetTodoByUserID(ctx context.Context, userID string) ([]util.Todo, error)
	UpdateTodo(ctx context.Context, todo util.Todo) (*util.Todo, error)
	PatchTodo(ctx context.Context, userID, todoID string, patchTodo util.PatchTodoInput) (*util.Todo, error)
	DeleteTodo(ctx context.Context, userID, todoID string) error
}

type Server struct {
	port int
	http *http.Server
	db   DBService
}

func NewServer() (*Server, error) {
	port, _ := strconv.Atoi(os.Getenv("PORT"))
	dbURL := os.Getenv("DB_URL")

	db, err := database.GetInstance(dbURL)
	if err != nil {
		return nil, err
	}

	if err := db.RunMigrations(); err != nil {
		return nil, err
	}

	app := &Server{
		port: port,
		db:   db,
	}

	app.http = &http.Server{
		Addr:         fmt.Sprintf(":%d", app.port),
		Handler:      http.TimeoutHandler(app.RegisterRoutes(), 10*time.Minute, "Server Timeout"),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  2 * time.Minute,
	}

	return app, nil
}

func (s *Server) Start() error {
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.http.Shutdown(ctx); err != nil {
		return fmt.Errorf("http shutdown error: %w", err)
	}

	if err := s.db.Close(); err != nil {
		return fmt.Errorf("database shutdown error: %w", err)
	}

	return nil
}
