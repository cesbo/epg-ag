package database_sqlite

import (
	"context"
	"database/sql"
	"log/slog"
	"path/filepath"
	"sync"

	"modernc.org/sqlite"
	_ "modernc.org/sqlite"
)

const (
	connectionString = "epg_agg.db"

	// https://theitsolutions.io/blog/modernc.org-sqlite-with-go
	// https://www.sqlite.org/pragma.html
	initSQL = `
		PRAGMA synchronous = NORMAL;
		PRAGMA temp_store = MEMORY;
		PRAGMA busy_timeout = 5000;
		PRAGMA automatic_index = true;
		PRAGMA foreign_keys = ON;
	`
)

var (
	db *sql.DB
)

func InitDatabase(dbLocation string) error {
	var err error
	sync.OnceFunc(func() {
		sqlite.RegisterConnectionHook(func(conn sqlite.ExecQuerierContext, _ string) error {
			_, err = conn.ExecContext(context.Background(), initSQL, nil)
			return err
		})

		db, err = sql.Open("sqlite", filepath.Join(dbLocation, connectionString))
	})()
	return err
}

func CloseDatabase() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

func DoInTransaction(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit()
}

func Vacuum(ctx context.Context) error {
	if db == nil {
		slog.Debug("failed to vacuum, db is not configured - skip")
		return nil
	}

	_, err := db.ExecContext(ctx, "VACUUM;")
	return err
}
