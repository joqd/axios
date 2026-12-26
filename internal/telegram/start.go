package telegram

import tele "gopkg.in/telebot.v4"

const (
	startTestEndpoint  = "start_test"
	startAboutEndpoint = "start_about"
	startCloseEndpoint = "start_close"
)

func startMenu() *tele.InputRichMessage {
	return &tele.InputRichMessage{
		Blocks: []tele.InputRichBlock{
			tele.InputRichBlockParagraph{
				Text: tele.RichText{Plain: startWelcome},
			},
			tele.InputRichBlockDivider{},
			tele.InputRichBlockButtons{
				Buttons: []tele.RichMessageButton{
					{
						Text:   tele.RichText{Plain: startTestButton},
						Unique: startTestEndpoint,
					},
					{
						Text:   tele.RichText{Plain: startAboutButton},
						Unique: startAboutEndpoint,
					},
					{
						Text:   tele.RichText{Plain: startCloseButton},
						Unique: startCloseEndpoint,
					},
				},
			},
		},
	}
}

func handleStart(c tele.Context) error {
	return c.Send(startMenu())
}

func handleStartTest(c tele.Context) error {
	if err := c.Respond(&tele.CallbackResponse{Text: startTestAnswer}); err != nil {
		return err
	}
	return c.Send(startTestReply)
}

func handleStartAbout(c tele.Context) error {
	if err := c.Respond(&tele.CallbackResponse{Text: startAboutAnswer}); err != nil {
		return err
	}
	return c.Send(startAboutReply)
}

func handleStartClose(c tele.Context) error {
	if err := c.Respond(&tele.CallbackResponse{Text: startCloseAnswer}); err != nil {
		return err
	}
	return c.Delete()
}
