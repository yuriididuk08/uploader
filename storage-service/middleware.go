package main

import (
	"context"
	"net/http"
	"strings"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := r.Header.Get("Authorization")
		if !strings.HasPrefix(t, "JWT-MOCK-") {
			http.Error(w, "unauthorized", 401)
			return
		}
		uid := strings.TrimPrefix(t, "JWT-MOCK-")
		ctx := context.WithValue(r.Context(), "user", uid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
