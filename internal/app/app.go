package app

import (
	"github.com/go-telegram/bot"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/ulugbek0217/kinobot/internal/app/kbot"
	"github.com/ulugbek0217/kinobot/internal/repository"
	"github.com/ulugbek0217/kinobot/internal/service"
)

// App holds all shared fields accross the application
type App struct {
	Store        repository.Store
	Logger       *zerolog.Logger
	BotHandlers  *kbot.BotHandlers
	Notification *service.NotificationService
}

// New creates a new App struct
func New(db *pgxpool.Pool, store repository.Store, botHandlers *kbot.BotHandlers, bot *bot.Bot, logger *zerolog.Logger) *App {
	return &App{
		Store:        store,
		BotHandlers:  botHandlers,
		Logger:       logger,
		Notification: service.NewNotificationService(store, bot, logger),
	}
}
