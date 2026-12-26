package telegram

import (
	"net/url"
	"strings"
)

const redactedToken = "[REDACTED]"

// RedactToken removes a bot token from text before it is logged or returned.
func RedactToken(text, token string) string {
	if text == "" || token == "" {
		return text
	}

	for _, candidate := range []string{token, url.QueryEscape(token), url.PathEscape(token)} {
		if candidate != "" {
			text = strings.ReplaceAll(text, candidate, redactedToken)
		}
	}
	return text
}
