package http

import (
	"fmt"
	"net/http"
	"strconv"

	"sse/internal/app/port"
	"sse/internal/domain"
)

type sseHandler struct{ connSvc port.ConnectionUseCase }

func newSSEHandler(connSvc port.ConnectionUseCase) http.Handler {
	return &sseHandler{connSvc: connSvc}
}

func (h *sseHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := parseUserID(r)
	if err != nil {
		writeError(w, httpError("userId is required and must be an integer"), http.StatusBadRequest)
		return
	}
	clientType, err := parseClientType(r)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	topics, err := parseTopics(r)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	client, err := h.connSvc.Connect(r.Context(), port.ConnectRequest{
		UserID:     userID,
		ClientType: clientType,
		Topics:     topics,
	})
	if err != nil {
		if err == domain.ErrTooManyConnections {
			writeError(w, err, http.StatusTooManyRequests)
		} else {
			writeError(w, err, http.StatusInternalServerError)
		}
		return
	}
	defer h.connSvc.Disconnect(r.Context(), client.ID)

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, httpError("streaming not supported"), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, "event: connected\ndata: {\"clientId\":%d}\n\n", client.ID)
	flusher.Flush()

	// Replay missed messages for reconnecting clients.
	if raw := r.Header.Get("Last-Event-ID"); raw != "" {
		if sinceID, err := strconv.ParseUint(raw, 10, 64); err == nil {
			for _, m := range h.connSvc.Replay(r.Context(), topics, sinceID) {
				writeSSEEvent(w, m)
			}
			flusher.Flush()
		}
	}

	streamMessages(r.Context(), w, flusher, client)
}

func streamMessages(ctx interface{ Done() <-chan struct{} }, w http.ResponseWriter, flusher http.Flusher, client *domain.Client) {
	for {
		select {
		case msg := <-client.Messages():
			writeSSEEvent(w, msg)
			flusher.Flush()
		case <-client.Closed():
			return
		case <-ctx.Done():
			return
		}
	}
}

func writeSSEEvent(w http.ResponseWriter, msg domain.Message) {
	if msg.Kind == domain.KindHeartbeat {
		fmt.Fprintf(w, "event: ping\ndata: %s\n\n", msg.Payload)
		return
	}
	if msg.ID > 0 {
		fmt.Fprintf(w, "id: %d\n", msg.ID)
	}
	fmt.Fprintf(w, "data: %s\n\n", msg.Payload)
}
