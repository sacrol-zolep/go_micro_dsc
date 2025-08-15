package main

import (
	"net/http"
	"strings"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Encabezado de autorizacion requerido", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] != "valid-token" {
			cadsalida := "Invalido o token perdido "
			http.Error(w, cadsalida, http.StatusForbidden)
			return
		}

		next(w, r)
	}
}
