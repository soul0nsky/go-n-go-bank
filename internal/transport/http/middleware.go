package http

import (
	"context"
	"net/http"
	"strings"

	"go-n-go-bank/internal/core/port"
)

// ctxKey - неэкспортируемый тип ключа контекста (защита от коллизий со строковыми ключами).
type ctxKey int

const userIDKey ctxKey = iota

// TokenParser извлекает userID из строкового JWT. Реализуется adapter/auth.JWTManager.
type TokenParser interface {
	Parse(token string) (int64, error)
}

type AuthMiddleware struct {
	parser TokenParser
	log    port.Logger
}

func NewAuthMiddleware(parser TokenParser, log port.Logger) *AuthMiddleware {
	return &AuthMiddleware{parser: parser, log: log}
}

// Middleware - функция-обёртка для gorilla/mux (router.Use).
func (m *AuthMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			writeJSON(w, http.StatusUnauthorized, errorBody{Error: "требуется заголовок Authorization"})
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		userID, err := m.parser.Parse(token)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, errorBody{Error: "невалидный или просроченный токен"})
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func userIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey).(int64)
	return id, ok
}
