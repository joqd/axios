package handlers

import (
	"github.com/joqd/axios/internal/telegram/ui"
	tele "gopkg.in/telebot.v4"
)

const (
	startTestEndpoint  = "start_test"
	startAboutEndpoint = "start_about"
	startCloseEndpoint = "start_close"
)

func start(c tele.Context) error {
	return c.Send(startMenu())
}

func startMenu() *tele.InputRichMessage {
	return ui.Menu(
		ui.StartWelcome,
		ui.Button{Text: ui.StartTestButton, Unique: startTestEndpoint},
		ui.Button{Text: ui.StartAboutButton, Unique: startAboutEndpoint},
		ui.Button{Text: ui.StartCloseButton, Unique: startCloseEndpoint},
	)
}

func startTest(c tele.Context) error {
	if err := c.Respond(&tele.CallbackResponse{Text: ui.StartTestAnswer}); err != nil {
		return err
	}
	return c.Send(ui.StartTestReply)
}

func startAbout(c tele.Context) error {
	if err := c.Respond(&tele.CallbackResponse{Text: ui.StartAboutAnswer}); err != nil {
		return err
	}
	return c.Send(ui.StartAboutReply)
}

func startClose(c tele.Context) error {
	if err := c.Respond(&tele.CallbackResponse{Text: ui.StartCloseAnswer}); err != nil {
		return err
	}
	return c.Delete()
}
