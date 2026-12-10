package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"go-template/internal/transport/httpserver/reqlog"
)

// AccessLog логирует запрос и ответ; тела обрезаются по лимиту и помечаются как обрезанные
func AccessLog(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			log := reqlog.WithTrace(log, r)
			requestBody := captureRequestBody(r)
			requestContentType := r.Header.Get("Content-Type")

			requestAttrs := []any{
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("query", r.URL.RawQuery),
				slog.String("remote_addr", r.RemoteAddr),
				slog.String("user_agent", r.UserAgent()),
				slog.Int64("content_length", r.ContentLength),
			}
			requestAttrs = append(requestAttrs, headerAttrs(r.Header, requestHeaders)...)
			requestAttrs = append(requestAttrs, bodyAttrs(requestContentType, requestBody)...)

			log.Info("http request", requestAttrs...)

			rw := w.(*responseWriter)

			// флаг сбрасывается только на нормальном выходе, при панике defer видит его поднятым
			panicked := true

			defer func() {
				status := rw.FinalStatus(panicked)

				responseAttrs := []any{
					slog.Duration("duration", time.Since(started)),
					slog.Int("status", status),
				}

				responseContentType := rw.Header().Get("Content-Type")
				responseAttrs = append(responseAttrs, headerAttrs(rw.Header(), responseHeaders)...)
				responseAttrs = append(responseAttrs, bodyAttrs(responseContentType, &rw.body)...)

				httpResponseMsg := "http response"

				// уровень ответа повторяет статус: 5xx — ошибка, 4xx — предупреждение
				switch {
				case status >= http.StatusInternalServerError:
					log.Error(httpResponseMsg, responseAttrs...)
				case status >= http.StatusBadRequest:
					log.Warn(httpResponseMsg, responseAttrs...)
				default:
					log.Info(httpResponseMsg, responseAttrs...)
				}
			}()

			next.ServeHTTP(rw, r)

			panicked = false
		})
	}
}
