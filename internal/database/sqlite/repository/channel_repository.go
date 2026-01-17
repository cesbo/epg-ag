package repository_sqlite

import (
	"context"
	"database/sql"
	"epg-aggregator/internal/database"
	"epg-aggregator/internal/domain"
	"fmt"
	"log/slog"
	"strings"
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

	QUERY_GET_CHANNELS_BY_IDS = `
		SELECT
			channel_id, channel_name
		FROM channels
		WHERE channel_id IN (%s);
	`
)

func NewChannelRepository(ctx context.Context, tx *sql.Tx) database.EpgChannelRepository {
	return &SqliteChannelRepository{
		ctx,
		tx,
	}
}

func (r *SqliteChannelRepository) Save(channel domain.EpgChannel) error {
	slog.Debug("Trying to save channel", "channel", channel)
	_, err := r.tx.ExecContext(
		r.ctx,
		QUERY_SAVE_CHANNEL,
		channel.Id,
		channel.Name,
	)
	return err
}

func (r *SqliteChannelRepository) GetByIds(ids []string) ([]domain.EpgChannel, error) {
	if len(ids) == 0 {
		return []domain.EpgChannel{}, nil
	}

	quotedIds := make([]string, 0, len(ids))
	for _, id := range ids {
		quotedIds = append(quotedIds, fmt.Sprintf("'%s'", id))
	}
	slog.Debug("Got the array", "ids", quotedIds)
	query := fmt.Sprintf(QUERY_GET_CHANNELS_BY_IDS, strings.Join(quotedIds, ", "))
	slog.Debug("the query is", "query", query)
	rows, err := r.tx.QueryContext(r.ctx, query)
	if err != nil {
		if err == sql.ErrNoRows {
			return []domain.EpgChannel{}, nil
		} else {
			return nil, err
		}
	}
	defer rows.Close()

	var channels []domain.EpgChannel
	for rows.Next() {
		var channel domain.EpgChannel
		if err := rows.Scan(&channel.Id, &channel.Name); err != nil {
			return nil, err
		}
		channels = append(channels, channel)
	}

	return channels, nil
}
