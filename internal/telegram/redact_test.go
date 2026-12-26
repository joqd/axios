package telegram

import (
	"net/url"
	"strings"
	"testing"

	"github.com/joqd/axios/internal/telegram/internal/testsupport"
)

func TestRedactToken(t *testing.T) {
	input := "raw=" + testsupport.TestToken + " query=" + url.QueryEscape(testsupport.TestToken)
	output := RedactToken(input, testsupport.TestToken)
	if strings.Contains(output, testsupport.TestToken) || strings.Contains(output, url.QueryEscape(testsupport.TestToken)) {
		t.Fatalf("RedactToken left the token in %q", output)
	}
}
