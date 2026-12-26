package handlers

import (
	"github.com/joqd/axios/internal/telegram/ui"
	tele "gopkg.in/telebot.v4"
)

func ping(c tele.Context) error {
	return c.Send(ui.Pong)
}
