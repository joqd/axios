package handlers

import tele "gopkg.in/telebot.v4"

// Register adds all bot commands and callback handlers to bot.
func Register(bot *tele.Bot) {
	bot.Handle("/ping", ping)
	bot.Handle("/start", start)
	bot.Handle(&tele.RichMessageButton{Unique: startTestEndpoint}, startTest)
	bot.Handle(&tele.RichMessageButton{Unique: startAboutEndpoint}, startAbout)
	bot.Handle(&tele.RichMessageButton{Unique: startCloseEndpoint}, startClose)
}
