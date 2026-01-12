package database_sqlite

import (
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
