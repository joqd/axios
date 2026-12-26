package telegram

import (
	"net/url"
	"strings"
	"testing"
)

func TestRedactToken(t *testing.T) {
	const token = "123456:TEST-token"

	input := "raw=" + token + " query=" + url.QueryEscape(token)
	output := RedactToken(input, token)
	if strings.Contains(output, token) || strings.Contains(output, url.QueryEscape(token)) {
		t.Fatalf("RedactToken left the token in %q", output)
	}
}
