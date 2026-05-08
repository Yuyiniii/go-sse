package http

import (
	"net/http"
	"strconv"
	"strings"

	"sse/internal/app/port"
)

const (
	maxTopicCount  = 50
	maxTopicLength = 128
)

// RegisterRoutes wires all SSE and management endpoints onto mux.
// Using an explicit *http.ServeMux instead of the global DefaultServeMux makes
// the server testable and avoids route pollution in process-level tests.
func RegisterRoutes(mux *http.ServeMux, connSvc port.ConnectionUseCase, publishSvc port.PublishUseCase) {
	mux.Handle("/sse", newSSEHandler(connSvc))
	mux.HandleFunc("/subscribe", subscribeHandler(connSvc))
	mux.HandleFunc("/unsubscribe", unsubscribeHandler(connSvc))
	mux.HandleFunc("/status", statusHandler(connSvc))
	mux.HandleFunc("/publishByTopic", publishByTopicHandler(publishSvc))
	mux.HandleFunc("/publishByUserId", publishByUserHandler(publishSvc))
	mux.HandleFunc("/publishByClientType", publishByTypeHandler(publishSvc))
	mux.HandleFunc("/publishToClient", publishToClientHandler(publishSvc))
}

// --- shared parsing helpers ---

func parseUserID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.URL.Query().Get("userId"), 10, 64)
}

func parseClientID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.URL.Query().Get("clientId"), 10, 64)
}

func parseClientType(r *http.Request) (string, error) {
	v := r.URL.Query().Get("clientType")
	if v == "" {
		return "", errMissing("clientType")
	}
	return v, nil
}

func parseTopics(r *http.Request) ([]string, error) {
	raw := r.URL.Query().Get("topics")
	if raw == "" {
		return nil, errMissing("topics")
	}
	parts := strings.Split(raw, ",")
	if len(parts) > maxTopicCount {
		return nil, httpError("too many topics: max " + strconv.Itoa(maxTopicCount))
	}
	topics := make([]string, 0, len(parts))
	for _, t := range parts {
		t = strings.TrimSpace(t)
		if len(t) > maxTopicLength {
			return nil, httpError("topic name too long: max " + strconv.Itoa(maxTopicLength) + " characters")
		}
		if t != "" {
			topics = append(topics, t)
		}
	}
	if len(topics) == 0 {
		return nil, errMissing("topics")
	}
	return topics, nil
}

func writeError(w http.ResponseWriter, err error, status int) {
	http.Error(w, err.Error(), status)
}

type httpError string

func errMissing(field string) httpError { return httpError(field + " is required") }
func (e httpError) Error() string       { return string(e) }
