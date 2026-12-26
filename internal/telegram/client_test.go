package telegram

import (
	"net/http"
	"net/url"
	"testing"
)

func TestNewHTTPClientUsesProxyInDevelopment(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:9")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:9")
	t.Setenv("NO_PROXY", "api.telegram.org")

	proxyURL, err := url.Parse("socks5://127.0.0.1:10808")
	if err != nil {
		t.Fatalf("parse proxy: %v", err)
	}

	client := NewHTTPClient(proxyURL)
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport = %T, want *http.Transport", client.Transport)
	}
	if client.Timeout <= LongPollTimeout {
		t.Fatalf("client timeout = %v, want greater than long-poll timeout %v", client.Timeout, LongPollTimeout)
	}

	req, err := http.NewRequest(http.MethodGet, "https://api.telegram.org", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	got, err := transport.Proxy(req)
	if err != nil {
		t.Fatalf("proxy function: %v", err)
	}
	if got == nil || got.String() != proxyURL.String() {
		t.Fatalf("proxy = %v, want %v", got, proxyURL)
	}
}

func TestNewHTTPClientDirectInProduction(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:9")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:9")

	client := NewHTTPClient(nil)
	if client.Transport == http.DefaultTransport {
		t.Fatal("Telegram client must not use http.DefaultTransport")
	}
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport = %T, want *http.Transport", client.Transport)
	}
	if transport.Proxy != nil {
		t.Fatal("production transport must not use environment proxies")
	}
	if client.Timeout <= LongPollTimeout {
		t.Fatalf("client timeout = %v, want greater than long-poll timeout %v", client.Timeout, LongPollTimeout)
	}
}
