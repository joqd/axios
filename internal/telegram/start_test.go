package telegram

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path"
	"testing"
	"time"

	tele "gopkg.in/telebot.v4"
)

type apiRequest struct {
	method string
	body   map[string]any
}

func newFakeAPI(t *testing.T) (*httptest.Server, <-chan apiRequest) {
	t.Helper()

	requests := make(chan apiRequest, 16)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode %s request: %v", r.URL.Path, err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		method := path.Base(r.URL.Path)
		requests <- apiRequest{method: method, body: body}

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
	t.Cleanup(server.Close)

	return server, requests
}

func newTestBot(t *testing.T, server *httptest.Server) *tele.Bot {
	t.Helper()

	bot, err := newBot(options{
		token:   testToken,
		logger:  discardLogger(),
		apiURL:  server.URL,
		offline: true,
	})
	if err != nil {
		t.Fatalf("newBot: %v", err)
	}
	return bot
}

func receiveRequest(t *testing.T, requests <-chan apiRequest) apiRequest {
	t.Helper()

	select {
	case request := <-requests:
		return request
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for Telegram API request")
		return apiRequest{}
	}
}

func TestStartSendsRichMenu(t *testing.T) {
	server, requests := newFakeAPI(t)
	bot := newTestBot(t, server)

	bot.ProcessUpdate(tele.Update{
		ID: 1,
		Message: &tele.Message{
			ID:     1,
			Sender: &tele.User{ID: 7},
			Chat:   &tele.Chat{ID: 42, Type: tele.ChatPrivate},
			Text:   "/start",
		},
	})

	request := receiveRequest(t, requests)
	if request.method != "sendRichMessage" {
		t.Fatalf("method = %q, want sendRichMessage", request.method)
	}
	if request.body["chat_id"] != "42" {
		t.Fatalf("chat_id = %v, want 42", request.body["chat_id"])
	}

	rawRich, ok := request.body["rich_message"].(string)
	if !ok {
		t.Fatalf("rich_message = %T, want string", request.body["rich_message"])
	}

	var rich struct {
		Blocks []struct {
			Type    string `json:"type"`
			Text    string `json:"text"`
			Size    int    `json:"size"`
			Align   string `json:"align"`
			Buttons []struct {
				Text         string `json:"text"`
				Style        string `json:"style"`
				CallbackData string `json:"callback_data"`
			} `json:"buttons"`
		} `json:"blocks"`
	}
	if err := json.Unmarshal([]byte(rawRich), &rich); err != nil {
		t.Fatalf("decode rich_message: %v", err)
	}
	if len(rich.Blocks) != 3 {
		t.Fatalf("blocks = %d, want 3", len(rich.Blocks))
	}

	if rich.Blocks[0].Type != "heading" || rich.Blocks[0].Text != startHeading || rich.Blocks[0].Size != 1 {
		t.Fatalf("heading block = %+v", rich.Blocks[0])
	}
	if rich.Blocks[1].Type != "paragraph" || rich.Blocks[1].Text != startWelcome {
		t.Fatalf("paragraph block = %+v", rich.Blocks[1])
	}

	buttonsBlock := rich.Blocks[2]
	if buttonsBlock.Type != "buttons" || buttonsBlock.Align != "center" {
		t.Fatalf("buttons block = %+v", buttonsBlock)
	}
	if len(buttonsBlock.Buttons) != 3 {
		t.Fatalf("buttons = %d, want 3", len(buttonsBlock.Buttons))
	}

	wantButtons := []struct {
		text  string
		style string
		data  string
	}{
		{startTestButton, string(tele.ButtonStyleSuccess), "\f" + startTestEndpoint},
		{startAboutButton, string(tele.ButtonStylePrimary), "\f" + startAboutEndpoint},
		{startCloseButton, string(tele.ButtonStyleDanger), "\f" + startCloseEndpoint},
	}
	for i, want := range wantButtons {
		got := buttonsBlock.Buttons[i]
		if got.Text != want.text || got.Style != want.style || got.CallbackData != want.data {
			t.Fatalf("button[%d] = %+v, want text=%q style=%q data=%q", i, got, want.text, want.style, want.data)
		}
	}
}

func TestStartMenuCallbacks(t *testing.T) {
	tests := []struct {
		name        string
		endpoint    string
		wantAnswer  string
		wantMethod  string
		wantMessage string
	}{
		{
			name:        "test",
			endpoint:    startTestEndpoint,
			wantAnswer:  startTestAnswer,
			wantMethod:  "sendMessage",
			wantMessage: startTestReply,
		},
		{
			name:        "about",
			endpoint:    startAboutEndpoint,
			wantAnswer:  startAboutAnswer,
			wantMethod:  "sendMessage",
			wantMessage: startAboutReply,
		},
		{
			name:       "close",
			endpoint:   startCloseEndpoint,
			wantAnswer: startCloseAnswer,
			wantMethod: "deleteMessage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, requests := newFakeAPI(t)
			bot := newTestBot(t, server)

			bot.ProcessUpdate(tele.Update{
				ID: 1,
				Callback: &tele.Callback{
					ID:     "callback-1",
					Sender: &tele.User{ID: 7},
					Message: &tele.Message{
						ID:   99,
						Chat: &tele.Chat{ID: 42, Type: tele.ChatPrivate},
					},
					Data: "\f" + tt.endpoint,
				},
			})

			answer := receiveRequest(t, requests)
			if answer.method != "answerCallbackQuery" {
				t.Fatalf("method = %q, want answerCallbackQuery", answer.method)
			}
			if answer.body["callback_query_id"] != "callback-1" {
				t.Fatalf("callback_query_id = %v, want callback-1", answer.body["callback_query_id"])
			}
			if answer.body["text"] != tt.wantAnswer {
				t.Fatalf("answer text = %v, want %q", answer.body["text"], tt.wantAnswer)
			}

			action := receiveRequest(t, requests)
			if action.method != tt.wantMethod {
				t.Fatalf("method = %q, want %q", action.method, tt.wantMethod)
			}
			if action.body["chat_id"] != "42" {
				t.Fatalf("chat_id = %v, want 42", action.body["chat_id"])
			}
			if tt.wantMessage != "" && action.body["text"] != tt.wantMessage {
				t.Fatalf("message = %v, want %q", action.body["text"], tt.wantMessage)
			}
		})
	}
}
