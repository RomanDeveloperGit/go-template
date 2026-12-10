package middleware

import (
	"log/slog"
	"net/http"
	"strings"
)

// requestHeaders — заголовки запроса для лога; Authorization и Cookie сюда не входят:
// секреты в логах не нужны
var requestHeaders = []string{
	"Accept",
	"Accept-Encoding",
	"Accept-Language",
	"Content-Encoding",
	"Content-Type",
	"Origin",
	"Referer",
	"X-Forwarded-For",
	"X-Forwarded-Host",
	"X-Real-Ip",
}

// responseHeaders — заголовки ответа для лога; тело и его тип логируются отдельно
var responseHeaders = []string{
	"Cache-Control",
	"Content-Encoding",
	"Content-Type",
	"Etag",
	"Location",
	"Retry-After",
}

// headerAttrs собирает атрибуты заголовков из списка, пропуская отсутствующие;
// имя приводится к виду атрибута: Accept-Encoding → accept_encoding
func headerAttrs(header http.Header, names []string) []any {
	attrs := make([]any, 0, len(names))

	for _, name := range names {
		value := header.Get(name)
		if value == "" {
			continue
		}

		key := strings.ToLower(strings.ReplaceAll(name, "-", "_"))
		attrs = append(attrs, slog.String(key, value))
	}

	return attrs
}
