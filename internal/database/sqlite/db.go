package database_sqlite

import (
	"context"
	"database/sql"
	"sync"

	"modernc.org/sqlite"
	_ "modernc.org/sqlite"
)

const (
	connectionString = "epg_agg.db"

	initSQL = `
		PRAGMA journal_mode = WAL;
		PRAGMA synchronous = NORMAL;
		PRAGMA temp_store = MEMORY;
		PRAGMA mmap_size = 30000000000; -- 30GB
		PRAGMA busy_timeout = 5000;
		PRAGMA automatic_index = true;
		PRAGMA foreign_keys = ON;
		PRAGMA analysis_limit = 1000;
		PRAGMA trusted_schema = OFF;
	`
)

var (
	db *sql.DB
)

func InitDatabase() error {
	var err error
	sync.OnceFunc(func() {
		sqlite.RegisterConnectionHook(func(conn sqlite.ExecQuerierContext, _ string) error {
			_, err = conn.ExecContext(context.Background(), initSQL, nil)
			return err
		})

		db, err = sql.Open("sqlite", connectionString)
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
