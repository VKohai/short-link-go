package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/vkohai/short-link/configs"
	"github.com/vkohai/short-link/pkg/jwt"
)

type contextKey string

const (
	EmailCtxKey     contextKey = "Email"
	ExpiresAtCtxKey contextKey = "ExpiresAt"
)

func writeUnauth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte("Unauthorized. Visit " + r.URL.Hostname() + "/auth/register"))
}

func Authorize(next http.Handler, config *configs.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization := r.Header.Get("Authorization")
		if !strings.HasPrefix(authorization, "Bearer ") {
			writeUnauth(w, r)
			return
		}

		tokenString := strings.TrimPrefix(authorization, "Bearer ")
		if tokenString == "" {
			writeUnauth(w, r)
			return
		}

		isValid, payload := jwt.NewJwt(config.Auth.Secret).Parse(tokenString)
		if !isValid {
			writeUnauth(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), EmailCtxKey, payload.Email)
		req := r.WithContext(context.WithValue(ctx, ExpiresAtCtxKey, payload.ExpiresAt))

		fmt.Println(payload)
		next.ServeHTTP(w, req)
	})
}
