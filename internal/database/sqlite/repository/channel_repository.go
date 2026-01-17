package repository_sqlite

import (
	"context"
	"database/sql"
	"epg-aggregator/internal/database"
	"epg-aggregator/internal/domain"
)

type SqliteChannelRepository struct {
	ctx context.Context
	tx  *sql.Tx
}

const (
	QUERY_SAVE_CHANNEL = `
		INSERT INTO channels
			(channel_id, channel_name)
		VALUES
			(?, ?);
	`
)

func NewChannelRepository(ctx context.Context, tx *sql.Tx) database.EpgChannelRepository {
	return &SqliteChannelRepository{
		ctx,
		tx,
	}
}

func (r *SqliteChannelRepository) Save(channel domain.EpgEventChannel) error {
	_, err := r.tx.ExecContext(
		r.ctx,
		QUERY_SAVE_EVENT,
		channel.Id,
		channel.Name,
	)
	return err
}
