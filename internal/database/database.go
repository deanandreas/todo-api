// Package database is to connect with database
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"todo_api/internal/util"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresDB struct {
	db *sql.DB
}

var (
	dbInstence *PostgresDB
	mu         sync.Mutex
)

func GetInstance(dbURL string) (*PostgresDB, error) {
	if dbInstence != nil {
		return dbInstence, nil
	}

	mu.Lock()
	defer mu.Unlock()

	if dbInstence != nil {
		return dbInstence, nil
	}

	dbInstence, err := connectToDB(dbURL)
	if err != nil {
		return nil, err
	}

	slog.Info("connected to db successfully!")
	return dbInstence, nil
}

func connectToDB(dbURL string) (*PostgresDB, error) {
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		return nil, fmt.Errorf("error to connect db: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error db is not alive: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &PostgresDB{db: db}, nil
}

func (p *PostgresDB) CreateUser(ctx context.Context, name, email, password string) (id string, createdAt time.Time, err error) {
	query := `INSERT INTO users (full_name, email, password_hash) VALUES ($1, $2, $3) RETURNING id, created_at;`

	hashPassword, err := util.HashPassword(password)
	if err != nil {
		return
	}

	err = p.db.QueryRowContext(ctx, query, name, email, hashPassword).Scan(&id, &createdAt)

	return id, createdAt, err
}

func (p *PostgresDB) GetUserByEmail(ctx context.Context, email string) (user util.User, err error) {
	query := `SELECT id, full_name, email, password_hash, created_at FROM users WHERE email=$1;`

	err = p.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt)
	if err != nil {
		slog.Info("failed to find user in db", "error", err)
		return util.User{}, errors.New("invalid email")
	}

	return user, err
}

func (p *PostgresDB) CreateTodo(ctx context.Context, title, description, userID string, isCompleted bool) (id string, createdAt time.Time, err error) {
	query := `INSERT INTO todos (title, description, user_id, is_completed) VALUES ($1, $2, $3, $4) RETURNING id, created_at;`

	err = p.db.QueryRowContext(ctx, query, title, description, userID, isCompleted).Scan(&id, &createdAt)
	if err != nil {
		slog.Info("failed to insert todo to db", "error", err)
		return
	}

	return id, createdAt, nil
}

func (p *PostgresDB) Close() error {
	slog.Info("db closed")
	return p.db.Close()
}

func (p *PostgresDB) Health(ctx context.Context) map[string]string {
	stats := make(map[string]string)

	if err := p.db.PingContext(ctx); err != nil {
		stats["status"] = "down"
		stats["message"] = fmt.Sprintf("db err: %v", err)
		slog.Info("db down", "err", err)
		return stats
	}

	stats["status"] = "up"
	stats["is_healthy"] = "true"

	dbStats := p.db.Stats()
	stats["open_connections"] = strconv.Itoa(dbStats.OpenConnections)
	stats["in_used"] = strconv.Itoa(dbStats.InUse)
	stats["idle"] = strconv.Itoa(dbStats.Idle)
	stats["wait_count"] = strconv.FormatInt(dbStats.WaitCount, 10)
	stats["wait_duration"] = dbStats.WaitDuration.String()
	stats["max_idle_closed"] = strconv.FormatInt(dbStats.MaxIdleClosed, 10)
	stats["max_lifetime_closed"] = strconv.FormatInt(dbStats.MaxLifetimeClosed, 10)

	return stats
}

func (p *PostgresDB) GetTodoByUserID(ctx context.Context, userID string) (todos []util.Todo, err error) {
	query := `SELECT id, title, description, is_completed, created_at, updated_at FROM todos WHERE user_id=$1;`

	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		slog.Info("failed to get todo", "error", err)
		return nil, err
	}

	defer func() {
		if err := rows.Close(); err != nil {
			slog.Error("error in closing row", "error", err.Error())
		}
	}()

	for rows.Next() {
		var t util.Todo
		err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.IsCompleted, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			slog.Info("failed to scan the row", "error", err)
			return nil, err
		}
		todos = append(todos, t)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}

func (p *PostgresDB) UpdateTodo(ctx context.Context, todo util.Todo) (*util.Todo, error) {
	query := `
	UPDATE todos SET title = $1, description = $2, is_completed=$3, updated_at= NOW() WHERE user_id=$4 AND id=$5 
	RETURNING id, user_id, title, description, is_completed, created_at, updated_at;
	; `

	err := p.db.QueryRowContext(ctx, query, todo.Title, todo.Description, todo.IsCompleted, todo.UserID, todo.ID).Scan(
		&todo.ID, &todo.UserID, &todo.Title, &todo.Description, &todo.IsCompleted, &todo.CreatedAt, &todo.UpdatedAt,
	)
	if err != nil {
		slog.Error("failed to update todo", "error", err.Error())
		return nil, err
	}

	return &todo, nil
}

func (p *PostgresDB) PatchTodo(ctx context.Context, userID, todoID string, input util.PatchTodoInput) (*util.Todo, error) {
	if input.Title == nil && input.Description == nil && input.IsCompleted == nil {
		return nil, errors.New("no fields provided to update")
	}

	var updates []string
	var args []any
	argsID := 1

	if input.Title != nil {
		updates = append(updates, fmt.Sprintf("title = $%d", argsID))
		args = append(args, *input.Title)
		argsID++
	}

	if input.Description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argsID))
		args = append(args, *input.Description)
		argsID++
	}

	if input.IsCompleted != nil {
		updates = append(updates, fmt.Sprintf("is_completed = $%d", argsID))
		args = append(args, *input.IsCompleted)
		argsID++
	}

	// Always update the timestamp
	updates = append(updates, "updated_at = NOW()")

	// Join all the update strings with a comma automatically!
	// Example result: "title = $1, description = $2, updated_at = NOW()"
	queryString := fmt.Sprintf(
		`UPDATE todos SET %s WHERE user_id = $%d AND id = $%d RETURNING id, user_id, title, description, is_completed, created_at, updated_at;`,
		strings.Join(updates, ", "), // Joins them with commas
		argsID,
		argsID+1,
	)

	// Append the remaining WHERE clause arguments
	args = append(args, userID, todoID)

	var todo util.Todo
	err := p.db.QueryRowContext(ctx, queryString, args...).Scan(
		&todo.ID, &todo.UserID, &todo.Title, &todo.Description, &todo.IsCompleted, &todo.CreatedAt, &todo.UpdatedAt,
	)
	if err != nil {
		slog.Error("failed to update todo fields", "error", err.Error())
		return nil, err
	}

	return &todo, nil
}

func (p *PostgresDB) DeleteTodo(ctx context.Context, userID, todoID string) error {
	query := `DELETE FROM todos WHERE user_id=$1 AND id=$2;`

	result, err := p.db.ExecContext(ctx, query, userID, todoID)
	if err != nil {
		slog.Error("error in deleting todo", "error", err)
		return errors.New("failed to delete todo")
	}

	affectedRow, err := result.RowsAffected()
	if err != nil || affectedRow == 0 {
		return errors.New("todo does not exist")
	}

	return nil
}
