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
			tele.InputRichBlockSectionHeading{
				Text: tele.RichText{Plain: startHeading},
				Size: 1,
			},
			tele.InputRichBlockParagraph{
				Text: tele.RichText{Plain: startWelcome},
			},
			tele.InputRichBlockButtons{
				Align: "center",
				Buttons: []tele.RichMessageButton{
					{
						Text:   tele.RichText{Plain: startTestButton},
						Style:  tele.ButtonStyleSuccess,
						Unique: startTestEndpoint,
					},
					{
						Text:   tele.RichText{Plain: startAboutButton},
						Style:  tele.ButtonStylePrimary,
						Unique: startAboutEndpoint,
					},
					{
						Text:   tele.RichText{Plain: startCloseButton},
						Style:  tele.ButtonStyleDanger,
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
