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
			(?1, ?2)
		ON CONFLICT(channel_id)
		DO UPDATE SET channel_name = ?2 WHERE channel_id = ?1
		;
	`

	QUERY_GET_CHANNELS_BY_IDS = `
		SELECT
			channel_id, channel_name
		FROM channels
		WHERE channel_id IN (%s);
	`

	QUERY_GET_CHANNELS_WITHOUT_EVENTS = `
		SELECT DISTINCT channel_id
		FROM channels ch
		LEFT JOIN events e ON ch.channel_id = e.channel_id
		WHERE e.channel_id IS NULL;
	`

	QUERY_DELETE_CHANNELS_BY_IDS = `
		DELETE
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

	query := prepQueryWithIds(QUERY_GET_CHANNELS_BY_IDS, ids)
	rows, err := r.tx.QueryContext(r.ctx, query)
	if err != nil {
		if err == sql.ErrNoRows {
			return []domain.EpgChannel{}, nil
		} else {
			return nil, err
		}
	}
	defer rows.Close()

	channels := make([]domain.EpgChannel, 0, len(ids))
	for rows.Next() {
		var channel domain.EpgChannel
		if err := rows.Scan(&channel.Id, &channel.Name); err != nil {
			return nil, err
		}
		channels = append(channels, channel)
	}

	return channels, nil
}

func (r *SqliteChannelRepository) DeleteChannelsWithoutEvents() error {
	rows, err := r.tx.QueryContext(r.ctx, QUERY_GET_CHANNELS_WITHOUT_EVENTS)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		} else {
			return err
		}
	}
	defer rows.Close()

	var channelIds []string
	for rows.Next() {
		var channelId string
		rows.Scan(&channelId)
		channelIds = append(channelIds, channelId)
	}

	query := prepQueryWithIds(QUERY_DELETE_CHANNELS_BY_IDS, channelIds)

	_, err = r.tx.ExecContext(
		r.ctx,
		query,
	)
	return err
}

func prepQueryWithIds(query string, ids []string) string {
	quotedIds := make([]string, 0, len(ids))
	for _, id := range ids {
		quotedIds = append(quotedIds, fmt.Sprintf("'%s'", id))
	}
	return fmt.Sprintf(query, strings.Join(quotedIds, ", "))
}
