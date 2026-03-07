package main

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/joho/godotenv/autoload"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/ulugbek0217/kinobot/app"
	"github.com/ulugbek0217/kinobot/app/api"
	"github.com/ulugbek0217/kinobot/app/kbot"
	"github.com/ulugbek0217/kinobot/database"
	"github.com/ulugbek0217/kinobot/repository"
)

func main() {
	// Init zerolog logger with unix time format
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	var logger = zerolog.New(os.Stdout).With().Timestamp().Caller().Logger()
	if os.Getenv("LEVEL") == "dev" {
		logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stdout,
			NoColor:    false,
			TimeFormat: "2006-01-02 15:04:05",
			PartsOrder: []string{"time", "level", "message"},
		})
	}

	// Database Source Name, db url to connect to db
	var dsn = fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=disable",
		os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_HOST"), os.Getenv("POSTGRES_DB"))
	fmt.Println(dsn)
	var ctx, cancel = context.WithCancel(context.Background())
	defer cancel()

	// Create a database connection pool
	var pool, err = CreateDBConnection(dsn)
	defer pool.Close()
	if err != nil {
		logger.Fatal().Err(err).Msg("error creating connection pool")
	}

	if pool.Ping(ctx) != nil {
		logger.Fatal().Err(err).Msg("error unable to ping databse")
	}

	// Run database migrations
	database.RunMigrations(dsn, &logger)

	// Create store which contains all database methods
	store := repository.NewStore(pool)
	var bh = kbot.NewHandlers(store, &logger)

	// Create a bot instace
	b, err := bh.InitBot(os.Getenv("BOT_TOKEN"))
	if err != nil {
		logger.Fatal().Err(err).Msg("error creating bot instance")
	}

	// Init App to store shared fields
	var application = app.New(pool, store, bh, b, &logger)
	application.BotHandlers = bh

	// Create an echo server
	server := api.NewServer(application, fmt.Sprintf(":%s", os.Getenv("PORT")), os.Getenv("JWT_SECRET"))

	// Run the bot instance at background
	wg := &sync.WaitGroup{}
	wg.Go(func() {
		defer wg.Done()
		logger.Info().Msg("Starting the bot...")
		b.Start(context.Background())
	})

	err = server.Start()
	if err != nil {
		logger.Fatal().Msgf("Couldn't start web server: %v", err)
	}
}

func CreateDBConnection(dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	// Database connection pool settings
	config.MaxConns = 25
	config.MinConns = 1
	config.MaxConnIdleTime = time.Minute * 5
	config.MaxConnLifetime = time.Hour

	return pgxpool.NewWithConfig(context.Background(), config)
}
