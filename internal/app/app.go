package app

import (
	"github.com/go-telegram/bot"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/ulugbek0217/kinobot/internal/database/sqlc"
)

type App struct {
	SQLC   *sqlc.Queries
	DB     *pgxpool.Pool
	Logger *zerolog.Logger
	Bot    *bot.Bot
}

// New creates a new store
func New(db *pgxpool.Pool, bot *bot.Bot, logger *zerolog.Logger) *App {
	return &App{
		DB:     db,
		SQLC:   sqlc.New(db),
		Bot:    bot,
		Logger: logger,
	}
}
