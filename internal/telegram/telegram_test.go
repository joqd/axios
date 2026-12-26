package telegram

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	tele "gopkg.in/telebot.v4"
)

const testToken = "123456:TEST-token"

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestPingRepliesPong(t *testing.T) {
	type sentMessage struct {
		ChatID string `json:"chat_id"`
		Text   string `json:"text"`
	}

	sent := make(chan sentMessage, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/sendMessage") {
			http.NotFound(w, r)
			return
		}

		var message sentMessage
		if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
			t.Errorf("decode sendMessage request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		sent <- message

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"result":{"message_id":1,"chat":{"id":42,"type":"private"},"text":"pong"}}`)
	}))
	t.Cleanup(server.Close)

	bot, err := newBot(options{
		token:   testToken,
		logger:  discardLogger(),
		apiURL:  server.URL,
		offline: true,
	})
	if err != nil {
		t.Fatalf("newBot: %v", err)
	}

	bot.ProcessUpdate(tele.Update{
		ID: 1,
		Message: &tele.Message{
			ID:     1,
			Sender: &tele.User{ID: 7},
			Chat:   &tele.Chat{ID: 42, Type: tele.ChatPrivate},
			Text:   "/ping",
		},
	})

	select {
	case message := <-sent:
		if message.Text != "pong" {
			t.Fatalf("reply = %q, want pong", message.Text)
		}
		if message.ChatID != "42" {
			t.Fatalf("chat_id = %q, want 42", message.ChatID)
		}
	default:
		t.Fatal("no sendMessage request was sent")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNewBotRedactsTokenFromStartupError(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return nil, errors.New("request to " + r.URL.String() + " failed")
		}),
	}

	_, err := newBot(options{
		token:  testToken,
		logger: discardLogger(),
		client: client,
		apiURL: "https://api.telegram.org",
	})
	if err == nil {
		t.Fatal("newBot succeeded with a failing transport")
	}
	if strings.Contains(err.Error(), testToken) {
		t.Fatalf("startup error contains token: %v", err)
	}
}

func TestOnErrorRedactsToken(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))

	bot, err := newBot(options{
		token:   testToken,
		logger:  logger,
		offline: true,
	})
	if err != nil {
		t.Fatalf("newBot: %v", err)
	}

	bot.OnError(errors.New("Post https://api.telegram.org/bot"+testToken+"/sendMessage: connection refused"), nil)

	output := logs.String()
	if strings.Contains(output, testToken) {
		t.Fatalf("OnError log contains token: %s", output)
	}
	if !strings.Contains(output, "[REDACTED]") {
		t.Fatalf("OnError log = %s, want redacted token", output)
	}
}

func TestRedactToken(t *testing.T) {
	input := "raw=" + testToken + " query=" + url.QueryEscape(testToken)
	output := RedactToken(input, testToken)
	if strings.Contains(output, testToken) || strings.Contains(output, url.QueryEscape(testToken)) {
		t.Fatalf("RedactToken left the token in %q", output)
	}
}
