package database_sqlite

import (
	"context"
	"database/sql"
	"sync"

	_ "modernc.org/sqlite"
)

const (
	connectionString = "epg_agg.db"
)

var (
	db *sql.DB
)

func InitDatabase() error {
	var err error
	sync.OnceFunc(func() {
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
