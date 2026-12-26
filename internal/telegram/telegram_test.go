package telegram

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/joqd/axios/internal/telegram/internal/testsupport"
	tele "gopkg.in/telebot.v4"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNewBotRegistersPing(t *testing.T) {
	server, requests := testsupport.NewFakeAPI(t)
	bot, err := newBot(options{
		token:   testsupport.TestToken,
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

	request := testsupport.Receive(t, requests)
	if request.Method != "sendMessage" {
		t.Fatalf("method = %q, want sendMessage", request.Method)
	}
	if request.Body["text"] != "pong" {
		t.Fatalf("reply = %v, want pong", request.Body["text"])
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
		token:  testsupport.TestToken,
		logger: discardLogger(),
		client: client,
		apiURL: "https://api.telegram.org",
	})
	if err == nil {
		t.Fatal("newBot succeeded with a failing transport")
	}
	if strings.Contains(err.Error(), testsupport.TestToken) {
		t.Fatalf("startup error contains token: %v", err)
	}
}

func TestOnErrorRedactsToken(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))

	bot, err := newBot(options{
		token:   testsupport.TestToken,
		logger:  logger,
		offline: true,
	})
	if err != nil {
		t.Fatalf("newBot: %v", err)
	}

	bot.OnError(errors.New("Post https://api.telegram.org/bot"+testsupport.TestToken+"/sendMessage: connection refused"), nil)

	output := logs.String()
	if strings.Contains(output, testsupport.TestToken) {
		t.Fatalf("OnError log contains token: %s", output)
	}
	if !strings.Contains(output, "[REDACTED]") {
		t.Fatalf("OnError log = %s, want redacted token", output)
	}
}
