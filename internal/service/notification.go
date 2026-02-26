package service

import (
	"github.com/go-telegram/bot"
	"github.com/rs/zerolog"
	"github.com/ulugbek0217/kinobot/internal/repository"
)

type NotificationService struct {
	repo   repository.Store
	bot    *bot.Bot
	logger *zerolog.Logger
}

func NewNotificationService(r repository.Store, b *bot.Bot, l *zerolog.Logger) *NotificationService {
	return &NotificationService{repo: r, bot: b, logger: l}
}
