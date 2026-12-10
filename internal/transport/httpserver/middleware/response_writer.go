package middleware

import "net/http"

// responseWriter запоминает статус и префикс тела для AccessLog;
// создаёт его Recovery, поэтому writer один на всю цепочку и лог видит дописанный 500
type responseWriter struct {
	http.ResponseWriter

	status int
	wrote  bool
	body   bodyCapture
}

// Status возвращает статус, который уйдёт клиенту. Если обработчик ничего не записал,
// это 200: net/http по умолчанию сам отправляет 200 с пустым телом
func (w *responseWriter) Status() int {
	if !w.wrote {
		return http.StatusOK
	}

	return w.status
}

// FinalStatus — статус, который в итоге увидит клиент: паника без записи тела
// превратится в 500 от Recovery, иначе это Status() (в том числе 200 по умолчанию)
func (w *responseWriter) FinalStatus(panicked bool) int {
	if panicked && !w.wrote {
		return http.StatusInternalServerError
	}

	return w.Status()
}

// Unwrap открывает исходный ResponseWriter для http.ResponseController (Flush, Hijack, SetDeadline)
func (w *responseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *responseWriter) WriteHeader(code int) {
	// Повторный WriteHeader игнорируется, чтобы статус после паники не перетёр уже отправленный
	if w.wrote {
		return
	}

	w.wrote = true
	w.status = code

	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}

	n, err := w.ResponseWriter.Write(p)

	w.body.capture(p[:n])

	return n, err
}
