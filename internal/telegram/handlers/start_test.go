package handlers_test

import (
	"encoding/json"
	"testing"

	"github.com/joqd/axios/internal/telegram/handlers"
	"github.com/joqd/axios/internal/telegram/internal/testsupport"
	"github.com/joqd/axios/internal/telegram/ui"
	tele "gopkg.in/telebot.v4"
)

const (
	testCallbackData  = "\fstart_test"
	aboutCallbackData = "\fstart_about"
	closeCallbackData = "\fstart_close"
)

func newTestBot(t *testing.T, server *testsupport.Server) *tele.Bot {
	t.Helper()

	bot, err := tele.NewBot(tele.Settings{
		URL:         server.URL,
		Token:       testsupport.TestToken,
		Offline:     true,
		Synchronous: true,
	})
	if err != nil {
		t.Fatalf("NewBot: %v", err)
	}
	handlers.Register(bot)
	return bot
}

func TestStartSendsRichMenu(t *testing.T) {
	server, requests := testsupport.NewFakeAPI(t)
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

	request := testsupport.Receive(t, requests)
	if request.Method != "sendRichMessage" {
		t.Fatalf("method = %q, want sendRichMessage", request.Method)
	}
	if request.Body["chat_id"] != "42" {
		t.Fatalf("chat_id = %v, want 42", request.Body["chat_id"])
	}

	rawRich, ok := request.Body["rich_message"].(string)
	if !ok {
		t.Fatalf("rich_message = %T, want string", request.Body["rich_message"])
	}

	var rich struct {
		Blocks []struct {
			Type    string `json:"type"`
			Text    string `json:"text"`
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

	if rich.Blocks[0].Type != "paragraph" || rich.Blocks[0].Text != ui.StartWelcome {
		t.Fatalf("paragraph block = %+v", rich.Blocks[0])
	}
	if rich.Blocks[1].Type != "divider" {
		t.Fatalf("separator block = %+v", rich.Blocks[1])
	}

	buttonsBlock := rich.Blocks[2]
	if buttonsBlock.Type != "buttons" || buttonsBlock.Align != "" {
		t.Fatalf("buttons block = %+v, want default left alignment", buttonsBlock)
	}
	if len(buttonsBlock.Buttons) != 3 {
		t.Fatalf("buttons = %d, want 3", len(buttonsBlock.Buttons))
	}

	wantButtons := []struct {
		text string
		data string
	}{
		{ui.StartTestButton, testCallbackData},
		{ui.StartAboutButton, aboutCallbackData},
		{ui.StartCloseButton, closeCallbackData},
	}
	for i, want := range wantButtons {
		got := buttonsBlock.Buttons[i]
		if got.Text != want.text || got.Style != "" || got.CallbackData != want.data {
			t.Fatalf("button[%d] = %+v, want plain text=%q data=%q without style", i, got, want.text, want.data)
		}
	}
}

func TestStartMenuCallbacks(t *testing.T) {
	tests := []struct {
		name         string
		callbackData string
		wantAnswer   string
		wantMethod   string
		wantMessage  string
	}{
		{
			name:         "test",
			callbackData: testCallbackData,
			wantAnswer:   ui.StartTestAnswer,
			wantMethod:   "sendMessage",
			wantMessage:  ui.StartTestReply,
		},
		{
			name:         "about",
			callbackData: aboutCallbackData,
			wantAnswer:   ui.StartAboutAnswer,
			wantMethod:   "sendMessage",
			wantMessage:  ui.StartAboutReply,
		},
		{
			name:         "close",
			callbackData: closeCallbackData,
			wantAnswer:   ui.StartCloseAnswer,
			wantMethod:   "deleteMessage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, requests := testsupport.NewFakeAPI(t)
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
					Data: tt.callbackData,
				},
			})

			answer := testsupport.Receive(t, requests)
			if answer.Method != "answerCallbackQuery" {
				t.Fatalf("method = %q, want answerCallbackQuery", answer.Method)
			}
			if answer.Body["callback_query_id"] != "callback-1" {
				t.Fatalf("callback_query_id = %v, want callback-1", answer.Body["callback_query_id"])
			}
			if answer.Body["text"] != tt.wantAnswer {
				t.Fatalf("answer text = %v, want %q", answer.Body["text"], tt.wantAnswer)
			}

			action := testsupport.Receive(t, requests)
			if action.Method != tt.wantMethod {
				t.Fatalf("method = %q, want %q", action.Method, tt.wantMethod)
			}
			if action.Body["chat_id"] != "42" {
				t.Fatalf("chat_id = %v, want 42", action.Body["chat_id"])
			}
			if tt.wantMessage != "" && action.Body["text"] != tt.wantMessage {
				t.Fatalf("message = %v, want %q", action.Body["text"], tt.wantMessage)
			}
		})
	}
}
