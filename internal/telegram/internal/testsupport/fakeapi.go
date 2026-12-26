package testsupport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path"
	"testing"
	"time"
)

const TestToken = "123456:TEST-token"

type Request struct {
	Method string
	Body   map[string]any
}

type Server struct {
	URL string
}

// NewFakeAPI starts a local fake Telegram Bot API server for tests.
func NewFakeAPI(t testing.TB) (*Server, <-chan Request) {
	t.Helper()

	requests := make(chan Request, 32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode %s request: %v", r.URL.Path, err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		method := path.Base(r.URL.Path)
		requests <- Request{Method: method, Body: body}

		var result any = true
		if method == "sendMessage" || method == "sendRichMessage" {
			result = map[string]any{
				"message_id": 1,
				"chat":       map[string]any{"id": 42, "type": "private"},
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": result})
	}))
	t.Cleanup(srv.Close)

	return &Server{URL: srv.URL}, requests
}

// Receive waits for the next recorded Bot API request.
func Receive(t testing.TB, requests <-chan Request) Request {
	t.Helper()

	select {
	case request := <-requests:
		return request
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for Telegram API request")
		return Request{}
	}
}
