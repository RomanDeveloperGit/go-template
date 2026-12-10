package middleware

import "net/http"

// Middleware оборачивает обработчик: цепочка собирается декларативно
type Middleware func(http.Handler) http.Handler

// Chain навешивает middleware снаружи внутрь в порядке перечисления: Chain(h, a, b) == a(b(h))
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}

	return h
}
