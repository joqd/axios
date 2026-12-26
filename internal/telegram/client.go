package telegram

import (
	"net"
	"net/http"
	"net/url"
	"time"
)

const (
	// LongPollTimeout is how long Telegram keeps a getUpdates request open.
	LongPollTimeout = 30 * time.Second

	// ClientTimeout is intentionally larger than LongPollTimeout so a normal
	// long-poll request has time to return before the HTTP client gives up.
	ClientTimeout = 60 * time.Second
)

// NewHTTPClient returns a Telegram-only HTTP client. It never mutates
// http.DefaultTransport and never reads HTTP_PROXY from the environment.
func NewHTTPClient(proxyURL *url.URL) *http.Client {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}

	if proxyURL != nil {
		transport.Proxy = http.ProxyURL(proxyURL)
	}

	return &http.Client{
		Transport: transport,
		Timeout:   ClientTimeout,
	}
}
