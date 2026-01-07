package http

import (
	"encoding/json"
	"log/slog"
	stdhttp "net/http"

	"github.com/google/uuid"
	"github.com/themoderngeek/event-ingestor/internal/domain"
	"github.com/themoderngeek/event-ingestor/internal/service"
)

type EventHandler struct {
	service service.IngestorService
}

func NewEventHandler(s service.IngestorService) *EventHandler {
	return &EventHandler{service: s}
}

type ingestRequest struct {
	Source  string                 `json:"source"`
	Payload map[string]interface{} `json:"payload"`
}

func (h *EventHandler) HandleIngest(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var req ingestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		stdhttp.Error(w, "invalid request body", stdhttp.StatusBadRequest)
		return
	}

	event := domain.Event{
		ID:      uuid.NewString(),
		Source:  req.Source,
		Payload: req.Payload,
	}

	if err := h.service.Ingest(r.Context(), event); err != nil {
		slog.Error("failed to ingest event", "error", err)
		stdhttp.Error(w, "internal server error", stdhttp.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(stdhttp.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "accepted"})
}
