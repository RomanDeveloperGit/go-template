package response

import (
	"encoding/json"
	"net/http"
)

// JSON отправляет payload клиенту с указанным кодом ответа
func JSON(w http.ResponseWriter, code int, payload any) {
	body, err := json.Marshal(payload)
	// На ошибке маршалинга тело уже не отправить в общем формате: fallback через http.Error,
	// чтобы не рекурсивно вызывать JSON на том же проблемном payload
	if err != nil {
		http.Error(
			w,
			http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError,
		)

		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)

	//nolint:errcheck,gosec // заголовок и код уже отправлены, ошибку записи тела клиенту не вернуть
	w.Write(body)

	//nolint:errcheck,gosec // завершающий перевод строки пишется после тела, ошибку вернуть нечем
	w.Write([]byte{'\n'})
}
