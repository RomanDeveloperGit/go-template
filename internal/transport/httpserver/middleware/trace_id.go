package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"

	"go-template/internal/transport/httpserver/traceid"
)

const (
	// traceIDHeader — заголовок запроса и ответа с идентификатором трассировки
	traceIDHeader = "X-Trace-Id"

	// traceIDBytes — размер id в байтах, в hex это 32 символа
	traceIDBytes = 16
)

// TraceID продолжает идентификатор вышестоящего сервиса или генерирует свой,
// кладёт его в контекст и отдаёт клиенту в заголовке ответа
func TraceID(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(traceIDHeader)
			if id == "" {
				generated, err := newTraceID()
				if err != nil {
					log.Error("http trace id generation failed",
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
						slog.Any("error", err),
					)
				} else {
					id = generated
				}
			}

			if id != "" {
				w.Header().Set(traceIDHeader, id)
			}

			next.ServeHTTP(w, r.WithContext(
				traceid.WithContext(r.Context(), id),
			))
		})
	}
}

// newTraceID генерирует 128-битный идентификатор
func newTraceID() (string, error) {
	b := make([]byte, traceIDBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random: %w", err)
	}

	return hex.EncodeToString(b), nil
}
