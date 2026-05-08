package http

import (
	"encoding/json"
	"net/http"

	"sse/internal/app/port"
	"sse/internal/domain"
)

func subscribeHandler(svc port.ConnectionUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clientID, err := parseClientID(r)
		if err != nil {
			writeError(w, httpError("clientId is required and must be an integer"), http.StatusBadRequest)
			return
		}
		topics, err := parseTopics(r)
		if err != nil {
			writeError(w, err, http.StatusBadRequest)
			return
		}
		if err := svc.Subscribe(r.Context(), clientID, topics); err != nil {
			if err == domain.ErrClientNotFound {
				writeError(w, err, http.StatusNotFound)
			} else {
				writeError(w, err, http.StatusInternalServerError)
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func unsubscribeHandler(svc port.ConnectionUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clientID, err := parseClientID(r)
		if err != nil {
			writeError(w, httpError("clientId is required and must be an integer"), http.StatusBadRequest)
			return
		}
		topics, err := parseTopics(r)
		if err != nil {
			writeError(w, err, http.StatusBadRequest)
			return
		}
		if err := svc.Unsubscribe(r.Context(), clientID, topics); err != nil {
			if err == domain.ErrClientNotFound {
				writeError(w, err, http.StatusNotFound)
			} else {
				writeError(w, err, http.StatusInternalServerError)
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func statusHandler(svc port.ConnectionUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats := svc.Status(r.Context())
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	}
}
