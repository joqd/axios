package ui

import tele "gopkg.in/telebot.v4"

// Button describes a plain Rich Button. Presentation rules are enforced by
// Menu, so callers only provide the label and callback endpoint.
type Button struct {
	Text   string
	Unique string
}

// Menu builds a plain Rich Message: a text paragraph, a divider, and buttons
// at the bottom. Buttons use default alignment and no styles.
func Menu(text string, buttons ...Button) *tele.InputRichMessage {
	items := make([]tele.RichMessageButton, 0, len(buttons))
	for _, button := range buttons {
		items = append(items, tele.RichMessageButton{
			Text:   tele.RichText{Plain: button.Text},
			Unique: button.Unique,
		})
	}

	return &tele.InputRichMessage{
		Blocks: []tele.InputRichBlock{
			tele.InputRichBlockParagraph{
				Text: tele.RichText{Plain: text},
			},
			tele.InputRichBlockDivider{},
			tele.InputRichBlockButtons{
				Buttons: items,
			},
		},
	}
}
