package telegram

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	tele "gopkg.in/telebot.v4"
)

type options struct {
	token    string
	proxyURL *url.URL
	logger   *slog.Logger
	client   *http.Client
	apiURL   string
	offline  bool
}

// New creates the Telegram bot, including the long-polling settings and the
// dedicated HTTP client used for Telegram requests.
func New(token string, proxyURL *url.URL, logger *slog.Logger) (*tele.Bot, error) {
	return newBot(options{
		token:    token,
		proxyURL: proxyURL,
		logger:   logger,
	})
}

func newBot(opts options) (*tele.Bot, error) {
	if opts.logger == nil {
		opts.logger = slog.Default()
	}

	client := opts.client
	if client == nil {
		client = NewHTTPClient(opts.proxyURL)
	}

	bot, err := tele.NewBot(tele.Settings{
		URL:         opts.apiURL,
		Token:       opts.token,
		Client:      client,
		Poller:      &tele.LongPoller{Timeout: LongPollTimeout},
		Synchronous: true,
		Offline:     opts.offline,
		OnError: func(err error, _ tele.Context) {
			opts.logger.Error("telegram request failed", "error", RedactToken(err.Error(), opts.token))
		},
	})
	if err != nil {
		return nil, errors.New(RedactToken(err.Error(), opts.token))
	}

	bot.Handle("/ping", handlePing)
	bot.Handle("/start", handleStart)
	bot.Handle(&tele.RichMessageButton{Unique: startTestEndpoint}, handleStartTest)
	bot.Handle(&tele.RichMessageButton{Unique: startAboutEndpoint}, handleStartAbout)
	bot.Handle(&tele.RichMessageButton{Unique: startCloseEndpoint}, handleStartClose)
	return bot, nil
}

func handlePing(c tele.Context) error {
	return c.Send(pongText)
}
