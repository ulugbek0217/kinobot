package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/go-telegram/bot"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/joho/godotenv/autoload"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/ulugbek0217/kinobot/internal/app"
	botHandlers "github.com/ulugbek0217/kinobot/internal/app/bot"
	"github.com/ulugbek0217/kinobot/internal/database"
	"github.com/ulugbek0217/kinobot/internal/database/sqlc"
)

func main() {
	// zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	var logger = zerolog.New(os.Stdout).With().Timestamp().Caller().Logger()
	if os.Getenv("LEVEL") == "dev" {
		logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stdout,
			NoColor:    false,
			TimeFormat: "2006-01-02 15:04:05",
		})
	}

	var dsn = fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=disable", os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD"), os.Getenv("POSTGRES_HOST"), os.Getenv("POSTGRES_DB"))
	fmt.Println(dsn)
	var ctx, cancel = context.WithCancel(context.Background())
	defer cancel()

	var pool, err = CreateDBConnection(dsn)
	defer pool.Close()
	if err != nil {
		logger.Fatal().Err(err).Msg("error creating connection pool")
	}

	if pool.Ping(ctx) != nil {
		logger.Fatal().Err(err).Msg("error unable to ping databse")
	}

	database.RunMigrations(dsn, &logger)

	var application = &app.App{
		SQLC:   sqlc.New(pool),
		DB:     pool,
		Logger: &logger,
	}

	var bh = botHandlers.NewHandlers(application)
	b, err := bot.New(os.Getenv("BOT_TOKEN"), bh.Options()...)
	if err != nil {
		logger.Fatal().Err(err).Msg("error creating bot instance")
	}

	application.Bot = b

	logger.Info().Msg("Starting the bot...")
	b.Start(context.Background())
}

func CreateDBConnection(dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	// Bot uchun ideal sozlamalar
	config.MaxConns = 25                     // Maksimal parallel ulanishlar soni
	config.MinConns = 1                      // Har doim ochiq turadigan ulanishlar
	config.MaxConnIdleTime = time.Minute * 5 // Ishlatilmayotgan connectionni yopish vaqti
	config.MaxConnLifetime = time.Hour       // Connectionni yangilash vaqti

	return pgxpool.NewWithConfig(context.Background(), config)
}
