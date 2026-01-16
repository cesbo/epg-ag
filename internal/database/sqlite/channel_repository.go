package database_sqlite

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

func NewChannelRepository(ctx context.Context, tx *sql.Tx) database.EpgChannelRepository {
	return &SqliteChannelRepository{
		ctx,
		tx,
	}
}

func (r *SqliteChannelRepository) Save(channel domain.EpgEventChannel) error {
	return nil
}
