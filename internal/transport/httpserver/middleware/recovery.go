package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"

	"go-template/internal/transport/httpserver/response"
	"go-template/internal/transport/httpserver/traceid"
)

// Recovery перехватывает панику обработчика, логирует её и отвечает 500,
// если тело ответа ещё не начало уходить клиенту
func Recovery(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rw := &responseWriter{ResponseWriter: w}

			//nolint:contextcheck // логгеру контекст не нужен, id текущего запроса берётся из заголовка
			defer func() {
				recovered := recover()
				if recovered == nil {
					return
				}

				// контекст r принадлежит внешнему слою и id от TraceID ещё не содержит,
				// зато TraceID выставил заголовок до вызова обработчика
				traceID := rw.Header().Get(traceIDHeader)

				log.Error("http request panicked",
					slog.String("trace_id", traceID),
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
					slog.Any("panic", recovered),
					slog.String("stack", string(debug.Stack())),
				)

				// ErrAbortHandler — штатный способ прервать обработку: net/http сам закроет
				// соединение, поэтому пробрасываем панику дальше как есть, без ответа 500
				if err, ok := recovered.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(recovered)
				}

				// Статус неизменяем после первой записи: если тело уже уходит клиенту,
				// 500 дописать нельзя — обрываем соединение, иначе обрезанный ответ примут за целый
				if rw.wrote {
					panic(http.ErrAbortHandler)
				}

				// BaseError читает trace_id из контекста: возвращаем туда id, снятый с заголовка
				response.BaseError(rw, r.WithContext(
					traceid.WithContext(r.Context(), traceID),
				), http.StatusInternalServerError)
			}()

			next.ServeHTTP(rw, r)
		})
	}
}
