package middleware

import (
	"bytes"
	"io"
	"net/http"
)

// maxBodyBytes ограничивает объём тела в логе: тело копируется в память,
// поэтому большие запросы и ответы обрезаются
const maxBodyBytes = 8 << 10

type bodyCapture struct {
	preview   []byte
	truncated bool
}

func (c *bodyCapture) capture(p []byte) {
	if c.truncated {
		return
	}

	if room := maxBodyBytes - len(c.preview); len(p) > room {
		p = p[:room]
		c.truncated = true
	}

	c.preview = append(c.preview, p...)
}

// captureRequestBody читает начало тела в буфер и возвращает прочитанное обратно в r.Body,
// чтобы хендлер получил тот же поток
func captureRequestBody(r *http.Request) *bodyCapture {
	body := &bodyCapture{}

	if r.Body == nil || r.Body == http.NoBody {
		return body
	}

	original := r.Body

	// Читаем на байт больше лимита: иначе «тело ровно в лимит» не отличить от «тело больше лимита»
	//nolint:errcheck,gosec // ошибку чтения получит хендлер, прочитав r.Body
	head, _ := io.ReadAll(io.LimitReader(original, maxBodyBytes+1))

	body.capture(head)

	r.Body = bodyReadCloser{
		Reader: io.MultiReader(bytes.NewReader(head), original),
		Closer: original,
	}

	return body
}

// bodyReadCloser отдаёт заранее прочитанное начало, а затем остаток исходного тела
type bodyReadCloser struct {
	io.Reader
	io.Closer
}
