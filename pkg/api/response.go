package api

import (
	"encoding/json"
	"net/http"
)

// StandardResponse envelopa qualquer resposta da sua plataforma.
type StandardResponse[T any] struct {
	Data  T      `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
	Meta  any    `json:"meta,omitempty"` // Flexibilidade para metadados
}

// OK envia uma resposta de sucesso (200 OK) formatada.
// O nome curto 'OK' melhora a legibilidade no consumidor.
func OK[T any](w http.ResponseWriter, data T) {
	send(w, http.StatusOK, StandardResponse[T]{
		Data: data,
	})
}

// Created envia uma resposta de criação (201 Created).
func Created[T any](w http.ResponseWriter, data T) {
	send(w, http.StatusCreated, StandardResponse[T]{
		Data: data,
	})
}

// Problem envia um erro formatado (rfc7807 style simplificado).
func Problem(w http.ResponseWriter, status int, detail string) {
	send(w, status, StandardResponse[any]{
		Error: detail,
	})
}

// BadRequest envia erro 400.
func BadRequest(w http.ResponseWriter, detail string) {
	Problem(w, http.StatusBadRequest, detail)
}

// Unauthorized envia erro 401.
func Unauthorized(w http.ResponseWriter, detail string) {
	Problem(w, http.StatusUnauthorized, detail)
}

// NotFound envia erro 404.
func NotFound(w http.ResponseWriter, detail string) {
	Problem(w, http.StatusNotFound, detail)
}

// InternalError envia erro 500.
func InternalError(w http.ResponseWriter, detail string) {
	Problem(w, http.StatusInternalServerError, detail)
}

// Função auxiliar privada para fazer o encode
func send(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// Fallback se encoding falhar
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"encoding failed"}`))
	}
}
