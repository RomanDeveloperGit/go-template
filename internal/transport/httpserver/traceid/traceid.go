package traceid

import "context"

type contextKey struct{}

// FromContext достаёт идентификатор, положенный middleware TraceID
func FromContext(ctx context.Context) string {
	id, _ := ctx.Value(contextKey{}).(string)

	return id
}

// WithContext кладёт идентификатор в контекст запроса
func WithContext(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}
