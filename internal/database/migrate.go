package database

import (
	"database/sql"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/rs/zerolog"
)

func RunMigrations(dsn string, logger *zerolog.Logger) {
	// 1. Vaqtinchalik connection ochamiz
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to open db for migrations")
	}
	defer db.Close() // Ish bitgach yopish shart!

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		logger.Fatal().Err(err).Msg("migration driver error")
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://internal/database/migrations",
		"postgres",
		driver,
	)
	if err != nil {
		logger.Fatal().Err(err).Msg("migration init error")
	}

	// 2. Migratsiyani yurgizamiz
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		logger.Fatal().Err(err).Msg("migration up error")
	}

	logger.Info().Msg("database migrated successfully")
}
