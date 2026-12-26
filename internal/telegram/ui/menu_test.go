package ui_test

import (
	"testing"

	"github.com/joqd/axios/internal/telegram/ui"
	tele "gopkg.in/telebot.v4"
)

func TestMenuBuildsPlainButtonsAtBottom(t *testing.T) {
	menu := ui.Menu("welcome",
		ui.Button{Text: "first", Unique: "first"},
		ui.Button{Text: "second", Unique: "second"},
	)

	if len(menu.Blocks) != 3 {
		t.Fatalf("blocks = %d, want 3", len(menu.Blocks))
	}

	paragraph, ok := menu.Blocks[0].(tele.InputRichBlockParagraph)
	if !ok || paragraph.Text.Plain != "welcome" {
		t.Fatalf("paragraph block = %#v", menu.Blocks[0])
	}
	if _, ok := menu.Blocks[1].(tele.InputRichBlockDivider); !ok {
		t.Fatalf("separator block = %T, want InputRichBlockDivider", menu.Blocks[1])
	}

	buttons, ok := menu.Blocks[2].(tele.InputRichBlockButtons)
	if !ok {
		t.Fatalf("buttons block = %T, want InputRichBlockButtons", menu.Blocks[2])
	}
	if buttons.Align != "" {
		t.Fatalf("align = %q, want default alignment", buttons.Align)
	}
	if len(buttons.Buttons) != 2 {
		t.Fatalf("buttons = %d, want 2", len(buttons.Buttons))
	}

	want := []ui.Button{
		{Text: "first", Unique: "first"},
		{Text: "second", Unique: "second"},
	}
	for i, wantButton := range want {
		got := buttons.Buttons[i]
		if got.Text.Plain != wantButton.Text || got.Unique != wantButton.Unique || got.Style != "" {
			t.Fatalf("button[%d] = %+v, want plain button %+v", i, got, wantButton)
		}
	}
}
