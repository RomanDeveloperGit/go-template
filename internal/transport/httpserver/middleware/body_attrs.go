package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
)

// bodyAttrs готовит атрибуты тела для лога: JSON уходит структурой,
// остальной текст — строкой, двоичное и пустое тело не логируется
func bodyAttrs(contentType string, body *bodyCapture) []any {
	kind := classifyContentType(contentType)
	if len(body.preview) == 0 || kind == bodySkipped {
		return nil
	}

	attrs := []any{slog.Any("body", bodyValue(kind, body.preview))}

	if body.truncated {
		attrs = append(attrs, slog.Bool("body_truncated", true))
	}

	return attrs
}

// bodyValue приводит тело к виду, который логгер сериализует как данные, а не как строку:
// структурным остаётся только JSON, невалидный JSON и прочий текст уходят строкой
func bodyValue(kind bodyKind, body []byte) any {
	if kind == bodyJSON {
		if compacted, ok := compactJSON(body); ok {
			return compacted
		}
	}

	// Невалидный UTF-8 заменяем на U+FFFD, иначе битые байты испортят запись лога
	return strings.ToValidUTF8(string(body), "\uFFFD")
}

// compactJSON сжимает JSON: исходное форматирование занимает в логе лишнее место;
// невалидный или обрезанный по лимиту JSON сжать нельзя — его логируем строкой
func compactJSON(body []byte) (json.RawMessage, bool) {
	var compacted bytes.Buffer
	if err := json.Compact(&compacted, body); err != nil {
		return nil, false
	}

	return compacted.Bytes(), true
}
