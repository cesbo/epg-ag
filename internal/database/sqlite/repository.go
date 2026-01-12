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

func InitDatabase() {
	sync.OnceFunc(func() {
		var err error
		db, err = sql.Open("sqlite", connectionString)

		if err != nil {
			panic(err)
		}
	})()
}

func CloseDatabase() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
