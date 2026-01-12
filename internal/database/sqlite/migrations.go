package database_sqlite

import (
	"embed"
	"errors"

	"github.com/pressly/goose/v3"
)

const (
	migrationTableName  = "epg_aggregator_migrations"
	migrationsSubfolder = "migrations"
)

var (
	ErrDatabaseNotInitialized = errors.New("the database connection is not initialized yet")

	//go:embed migrations/*
	migrationFiles embed.FS
)

func RunMigrations() error {
	if db == nil {
		return ErrDatabaseNotInitialized
	}

	goose.SetBaseFS(migrationFiles)
	if err := goose.SetDialect("sqlite3"); err != nil {
		return err
	}
	goose.SetTableName(migrationTableName)

	return goose.Up(db, migrationsSubfolder)
}
