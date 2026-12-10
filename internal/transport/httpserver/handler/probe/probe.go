package probe

import (
	"log/slog"
	"net/http"

	"go-template/internal/service/probe"
	"go-template/internal/transport/httpserver/handler/probe/dto"
	"go-template/internal/transport/httpserver/response"
)

type Handler struct {
	svc *probe.Service
	log *slog.Logger
}

func New(svc *probe.Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// Health — liveness-проба: процесс жив и обслуживает HTTP
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeOK(w)
}

// Ready — readiness-проба: сервер готов принимать трафик, если отвечают зависимости
func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Ready(r.Context()); err != nil {
		h.log.Warn("readiness probe failed", slog.Any("error", err))

		response.BaseError(w, r, http.StatusServiceUnavailable)

		return
	}

	writeOK(w)
}

func writeOK(w http.ResponseWriter) {
	response.JSON(w, http.StatusOK, dto.StatusResponse{
		Status: "ok",
	})
}
