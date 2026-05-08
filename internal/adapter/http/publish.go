package http

import (
	"net/http"

	"sse/internal/app/port"
)

func publishByTopicHandler(svc port.PublishUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		topic := r.URL.Query().Get("topic")
		if topic == "" {
			writeError(w, errMissing("topic"), http.StatusBadRequest)
			return
		}
		payload := []byte(r.URL.Query().Get("message"))
		if err := svc.ToTopic(r.Context(), topic, payload); err != nil {
			writeError(w, err, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func publishByUserHandler(svc port.PublishUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := parseUserID(r)
		if err != nil {
			writeError(w, httpError("userId is required and must be an integer"), http.StatusBadRequest)
			return
		}
		payload := []byte(r.URL.Query().Get("message"))
		if err := svc.ToUser(r.Context(), userID, payload); err != nil {
			writeError(w, err, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func publishByTypeHandler(svc port.PublishUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clientType, err := parseClientType(r)
		if err != nil {
			writeError(w, err, http.StatusBadRequest)
			return
		}
		payload := []byte(r.URL.Query().Get("message"))
		if err := svc.ToType(r.Context(), clientType, payload); err != nil {
			writeError(w, err, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func publishToClientHandler(svc port.PublishUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		payload := []byte(r.URL.Query().Get("message"))
		if err := svc.ToClient(r.Context(), userID, clientType, payload); err != nil {
			writeError(w, err, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
