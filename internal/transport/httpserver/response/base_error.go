package response

import (
	"net/http"

	"go-template/internal/transport/httpserver/traceid"
)

// baseError — единый формат ошибки; traceId позволяет сопоставить ответ с логами
type baseError struct {
	Status  int    `json:"status"`
	Title   string `json:"title"`
	TraceID string `json:"traceId"`
}

// BaseError отвечает клиенту ошибкой в общем формате, код определяет и статус, и заголовок
func BaseError(w http.ResponseWriter, r *http.Request, code int) {
	JSON(w, code, baseError{
		Status:  code,
		Title:   http.StatusText(code),
		TraceID: traceid.FromContext(r.Context()),
	})
}
