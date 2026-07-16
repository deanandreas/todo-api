package server

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"todo_api/internal/util"
)

func (s *Server) CreateTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userIDKey).(string)
	if !ok {
		util.WriteJSON(w, http.StatusInternalServerError, "failed to parse context tracking", nil)
		return
	}
	var todo util.Todo
	if err := util.ReadJSON(w, r, &todo); err != nil {
		util.WriteJSON(w, http.StatusUnprocessableEntity, "Invalid or malformatted JSON payload", nil)
		return
	}

	if todo.Title == "" || todo.Description == "" {
		util.WriteJSON(w, http.StatusBadRequest, "body must contain title and description", nil)
		return
	}

	id, createdAt, err := s.db.CreateTodo(r.Context(), todo.Title, todo.Description, userID, todo.IsCompleted)
	if err != nil {
		util.WriteJSON(w, http.StatusInternalServerError, "failed to create todo", nil)
		return
	}

	todo.ID = id
	todo.CreatedAt = createdAt

	util.WriteJSON(w, http.StatusCreated, "todo created successfully", todo)
}

func (s *Server) ListTodos(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userIDKey).(string)
	if !ok {
		util.WriteJSON(w, http.StatusInternalServerError, "failed to parse context tracking", nil)
		return
	}

	todos, err := s.db.GetTodoByUserID(r.Context(), userID)
	if err != nil {
		slog.Error("error in getting todo", "error", err.Error())
		util.WriteJSON(w, http.StatusInternalServerError, "failed to fetch todo", nil)
		return
	}

	util.WriteJSON(w, http.StatusOK, "todo fetched successfully", todos)
}

func (s *Server) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userIDKey).(string)
	if !ok || userID == "" {
		util.WriteJSON(w, http.StatusInternalServerError, "failed to parse context tracking", nil)
		return
	}

	id := r.PathValue("id")
	if id == "" {
		util.WriteJSON(w, http.StatusBadRequest, "Missing todo ID in path", nil)
		return
	}
	var todo util.Todo
	if err := util.ReadJSON(w, r, &todo); err != nil {
		util.WriteJSON(w, http.StatusUnprocessableEntity, "Invalid or malformatted JSON payload", nil)
		return
	}

	if todo.Title == "" || todo.Description == "" {
		util.WriteJSON(w, http.StatusBadRequest, "body must contain title and description", nil)
		return
	}
	todo.ID = id
	todo.UserID = userID

	updatedTodo, err := s.db.UpdateTodo(r.Context(), todo)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			util.WriteJSON(w, http.StatusNotFound, "Todo Not found or unauthorized", nil)
			return
		}
		util.WriteJSON(w, http.StatusInternalServerError, "Failed to update todo", nil)
		return
	}

	util.WriteJSON(w, http.StatusOK, "todo updated successfully", updatedTodo)
}

func (s *Server) PatchTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userIDKey).(string)
	if !ok || userID == "" {
		util.WriteJSON(w, http.StatusInternalServerError, "failed to parse context tracking", nil)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		util.WriteJSON(w, http.StatusBadRequest, "missing todo id in path", nil)
		return
	}
	var payload util.PatchTodoInput
	if err := util.ReadJSON(w, r, &payload); err != nil {
		util.WriteJSON(w, http.StatusUnprocessableEntity, "invalid or malformatted JSON payload", nil)
		return
	}

	if payload.Description == nil && payload.Title == nil && payload.IsCompleted == nil {
		util.WriteJSON(w, http.StatusBadRequest, "body must contain at list title or description or is_completed", nil)
		return
	}

	todo, err := s.db.PatchTodo(r.Context(), userID, id, payload)
	if err != nil {
		util.WriteJSON(w, http.StatusInternalServerError, "failed to update todo", nil)
		return
	}

	util.WriteJSON(w, http.StatusOK, "todo ToggleTodo successfully", todo)
}

func (s *Server) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userIDKey).(string)
	if !ok || userID == "" {
		util.WriteJSON(w, http.StatusInternalServerError, "failed to parse context tracking", nil)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		util.WriteJSON(w, http.StatusBadRequest, "missing todo id in path", nil)
		return
	}

	err := s.db.DeleteTodo(r.Context(), userID, id)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			util.WriteJSON(w, http.StatusBadRequest, "todo does not exist", nil)
			return
		}
		util.WriteJSON(w, http.StatusInternalServerError, "failed to delete todo", nil)
		return
	}

	util.WriteJSON(w, http.StatusNoContent, "todo deleted successfully", nil)
}
