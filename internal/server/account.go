package server

import (
	"log/slog"
	"net/http"
	"strings"

	"todo_api/internal/util"
)

func (s *Server) Register(w http.ResponseWriter, r *http.Request) {
	var user util.User

	if err := util.ReadJSON(w, r, &user); err != nil {
		util.WriteJSON(w, http.StatusUnprocessableEntity, "Invalid or malformatted JSON payload", nil)
		return
	}

	if !strings.Contains(user.Email, "@") || user.Name == "" || user.Password == "" {
		util.WriteJSON(w, http.StatusBadRequest, "Body must contain name, email, and password", nil)
		return
	}

	// >> DATABASE LOGIC <<
	id, createdAt, err := s.db.CreateUser(r.Context(), user.Name, user.Email, user.Password)
	if err != nil {
		slog.Info("failed to save user", "error", err.Error())
		if strings.Contains(err.Error(), "unique constraint") || strings.Contains(err.Error(), "duplicate key value") {
			util.WriteJSON(w, http.StatusConflict, "Email address is already registered", nil)
			return
		}
		util.WriteJSON(w, http.StatusInternalServerError, "server error", nil)
		return
	}

	user.ID = id
	user.CreatedAt = createdAt
	usr := user.MapToResp()

	// >> GENERATE JWT LOGIC <<
	token, err := util.GenerateJWT(user.ID)
	if err != nil {
		slog.Info("GenerateJWT", "error", err.Error())
		util.WriteJSON(w, http.StatusInternalServerError, "failed to GenerateJWT", user)
		return
	}

	resp := map[string]any{
		"token": token,
		"user":  usr,
	}

	util.WriteJSON(w, http.StatusCreated, "user created successfully", resp)
}

func (s *Server) Login(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	err := util.ReadJSON(w, r, &payload)
	if err != nil {
		util.WriteJSON(w, http.StatusUnprocessableEntity, "Invalid or malformatted JSON payload", nil)
		return
	}

	if !strings.Contains(payload.Email, "@") || payload.Password == "" {
		util.WriteJSON(w, http.StatusBadRequest, "Body must contain valid email and password", nil)
		return
	}

	user, err := s.db.GetUserByEmail(r.Context(), payload.Email)
	if err != nil {
		util.WriteJSON(w, http.StatusUnauthorized, "Invalid email or password", nil)
		return
	}

	if ok := util.CheckHashPassword(payload.Password, user.Password); !ok {
		util.WriteJSON(w, http.StatusUnauthorized, "Invalid email or password", nil)
		return
	}

	token, err := util.GenerateJWT(user.ID)
	if err != nil {
		slog.Info("GenerateJWT error", "error", err)
		util.WriteJSON(w, http.StatusInternalServerError, "failed to generate json web token", nil)
		return
	}
	usr := user.MapToResp()

	resp := map[string]any{
		"token": token,
		"user":  usr,
	}

	util.WriteJSON(w, http.StatusOK, "Login Successfully", resp)
}

func (s *Server) Logout(w http.ResponseWriter, r *http.Request) {
	util.WriteJSON(w, http.StatusOK, "Logout Successfully", nil)
}
