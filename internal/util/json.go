package util

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
)

type APIResponse struct {
	Data    any    `json:"data"`
	Message string `json:"message"`
	Ok      bool   `json:"ok"`
}

func WriteJSON(w http.ResponseWriter, statusCode int, message string, data any) {
	var isOk bool = statusCode >= 200 && statusCode < 300
	response := &APIResponse{
		Data:    data,
		Message: message,
		Ok:      isOk,
	}

	w.Header().Set("Content-Type", "applecation/json")
	w.WriteHeader(statusCode)
	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Println("WriteJSON encodeing error:", err)
	}
}

func ReadJSON(w http.ResponseWriter, r *http.Request, data any) error {
	var maxByte int64 = 1048567
	r.Body = http.MaxBytesReader(w, r.Body, maxByte)

	dec := json.NewDecoder(r.Body)

	err := dec.Decode(&data)
	if err != nil {
		return err
	}

	err = dec.Decode(&struct{}{})
	if err != io.EOF {
		return errors.New("body must only contian a single JSON object")
	}

	return nil
}
