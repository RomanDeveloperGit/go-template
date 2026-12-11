package test

import (
	"context"
	"net/http"
	"time"

	"go-template/internal/transport/httpserver/handler/test/dto"
	"go-template/internal/transport/httpserver/response"
)

type Handler struct{}

func New() *Handler {
	return &Handler{}
}

// GetV1 — тестовая ручка с искусственной задержкой 100 нс
func (h *Handler) GetV1(w http.ResponseWriter, r *http.Request) {
	delay(r.Context(), 100*time.Nanosecond)

	response.JSON(w, http.StatusAccepted, dto.GetV1Response{A: "a"})
}

// GetV2 — тестовая ручка с искусственной задержкой 300 мкс
func (h *Handler) GetV2(w http.ResponseWriter, r *http.Request) {
	delay(r.Context(), 300*time.Microsecond)

	response.JSON(w, http.StatusAccepted, dto.GetV2Response{B: "b"})
}

// GetV3 — тестовая ручка с искусственной задержкой 1 секунда
func (h *Handler) GetV3(w http.ResponseWriter, r *http.Request) {
	delay(r.Context(), time.Second)

	response.JSON(w, http.StatusAccepted, dto.GetV3Response{C: "c"})
}

// delay выжидает d, прерываясь по отмене контекста
func delay(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}

	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-t.C:
	case <-ctx.Done():
	}
}
