package database_sqlite

import (
	"context"
	"database/sql"
	"epg-aggregator/internal/database"
	"epg-aggregator/internal/domain"
	"time"
)

type SqliteEpgDataRepository struct {
	ctx context.Context
	tx  *sql.Tx
}

const (
	QUERY_SAVE_EVENT = `
		INSERT INTO events
			(channel_id, start_at, stops_at, contents)
		VALUES
			(?, ?, ?, ?);
	`
)

func NewEpgDataRepository(ctx context.Context, tx *sql.Tx) database.EpgDataRepository {
	return &SqliteEpgDataRepository{
		ctx,
		tx,
	}
}

func (r *SqliteEpgDataRepository) Save(event domain.EpgEvent, payload []byte) error {
	_, err := r.tx.ExecContext(
		r.ctx,
		QUERY_SAVE_EVENT,
		event.Channel,
		time.UnixMilli(event.StartUt),
		time.UnixMilli(event.StopUt),
		payload,
	)
	return err
}
