package kbot

import (
	"github.com/go-telegram/bot"
	"github.com/rs/zerolog"
	"github.com/ulugbek0217/kinobot/internal/repository"
)

type BotHandlers struct {
	store  repository.Store
	logger *zerolog.Logger
	tgBot  *bot.Bot
}

func NewHandlers(store repository.Store, l *zerolog.Logger) *BotHandlers {
	return &BotHandlers{
		store:  store,
		logger: l,
	}
}

func (h *BotHandlers) InitBot(token string) (*bot.Bot, error) {
	opts := []bot.Option{
		bot.WithMessageTextHandler("/start", bot.MatchTypeExact, h.Start),
		bot.WithDefaultHandler(h.DefaultHandler),
	}
	b, err := bot.New(token, opts...)
	if err != nil {
		return b, err
	}

	return b, nil
}

func (h *BotHandlers) Register(b *bot.Bot) {
	// Here you manually register your handlers
}
