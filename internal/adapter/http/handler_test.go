package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	adapterHttp "sse/internal/adapter/http"
	"sse/internal/app"
	"sse/internal/app/port"
	"sse/internal/domain"
	infraHub "sse/internal/infra/hub"
)

// buildServices wires up real in-memory services for handler tests.
func buildServices(t *testing.T) (port.ConnectionUseCase, port.PublishUseCase) {
	t.Helper()
	registry := infraHub.NewRegistry(10)
	router := infraHub.NewShardedRouter(8, 32)
	connSvc := app.NewConnectionService(registry, router, router, 64)
	publishSvc := app.NewPublishService(registry, router, router, connSvc, false)
	return connSvc, publishSvc
}

func TestStatus_Empty(t *testing.T) {
	connSvc, publishSvc := buildServices(t)
	mux := http.NewServeMux()
	adapterHttp.RegisterRoutes(mux, connSvc, publishSvc)

	r := httptest.NewRequest(http.MethodGet, "/status", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var stats []domain.ClientStatus
	if err := json.NewDecoder(w.Body).Decode(&stats); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(stats) != 0 {
		t.Fatalf("expected empty stats, got %v", stats)
	}
}

func TestPublishByTopic_MissingTopic(t *testing.T) {
	connSvc, publishSvc := buildServices(t)
	mux := http.NewServeMux()
	adapterHttp.RegisterRoutes(mux, connSvc, publishSvc)

	r := httptest.NewRequest(http.MethodGet, "/publishByTopic?message=hello", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestPublishByTopic_OK(t *testing.T) {
	connSvc, publishSvc := buildServices(t)
	mux := http.NewServeMux()
	adapterHttp.RegisterRoutes(mux, connSvc, publishSvc)

	r := httptest.NewRequest(http.MethodGet, "/publishByTopic?topic=news&message=hello", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
}

func TestSubscribe_ClientNotFound(t *testing.T) {
	connSvc, publishSvc := buildServices(t)
	mux := http.NewServeMux()
	adapterHttp.RegisterRoutes(mux, connSvc, publishSvc)

	r := httptest.NewRequest(http.MethodGet, "/subscribe?clientId=999&topics=news", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestSubscribeAndPublish(t *testing.T) {
	connSvc, publishSvc := buildServices(t)

	// Connect a client directly via use case
	client, err := connSvc.Connect(context.Background(), port.ConnectRequest{
		UserID:     1,
		ClientType: "web",
		Topics:     []string{"news"},
	})
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer connSvc.Disconnect(context.Background(), client.ID)

	// Publish via HTTP
	mux := http.NewServeMux()
	adapterHttp.RegisterRoutes(mux, connSvc, publishSvc)
	r := httptest.NewRequest(http.MethodGet, "/publishByTopic?topic=news&message=hello", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}

	// Message should arrive on client channel
	select {
	case msg := <-client.Messages():
		if string(msg.Payload) != "hello" {
			t.Fatalf("expected 'hello', got %q", msg.Payload)
		}
	default:
		t.Fatal("no message received on client channel")
	}
}

func TestParseTopics_Validation(t *testing.T) {
	connSvc, publishSvc := buildServices(t)
	mux := http.NewServeMux()
	adapterHttp.RegisterRoutes(mux, connSvc, publishSvc)

	cases := []struct {
		query  string
		status int
	}{
		{"/publishByTopic?topic=t&message=m", http.StatusNoContent},
		{"/subscribe?clientId=1&topics=", http.StatusBadRequest},
		{"/subscribe?clientId=1", http.StatusBadRequest},
	}
	for _, tc := range cases {
		r := httptest.NewRequest(http.MethodGet, tc.query, nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Errorf("%s: expected %d, got %d", tc.query, tc.status, w.Code)
		}
	}
}
