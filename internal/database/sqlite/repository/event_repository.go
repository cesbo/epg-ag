package repository_sqlite

import (
	"context"
	"database/sql"
	"epg-aggregator/internal/database"
	"epg-aggregator/internal/domain"
	"fmt"
	"log/slog"
	"time"
)

type sqliteEpgEventRepository struct {
	ctx context.Context
	tx  *sql.Tx
}

const (
	QUERY_SAVE_EVENT = `
		INSERT INTO events
			(event_id, channel_id, start_at, stops_at, content)
		VALUES
			(?1, ?2, ?3, ?4, ?5)
		ON CONFLICT(event_id)
		DO UPDATE SET
			channel_id = ?2,
			start_at = ?3,
			stops_at = ?4,
			content = ?5
		WHERE event_id = ?1
		;
	`

	QUERY_GET_RELEVANT_EVENTS = `
		SELECT
			event_id, channel_id, start_at, stops_at, content
		FROM events
		;
	`

	QUERY_DELETE_EXPIRED_EVENTS = `
		DELETE FROM events WHERE stops_at < ?1;
	`

	QUERY_DELETE_BY_CHANNEL_ID = `
		DELETE FROM events WHERE channel_id = ?1;
	`
)

func NewEpgEventRepository(ctx context.Context, tx *sql.Tx) database.EpgEventRepository {
	return &sqliteEpgEventRepository{
		ctx,
		tx,
	}
}

func (r *sqliteEpgEventRepository) Save(indexedFields domain.EpgEvent, fullEventJson []byte) error {
	slog.Debug("trying to save event", "event", indexedFields, "full json", fullEventJson)
	_, err := r.tx.ExecContext(
		r.ctx,
		QUERY_SAVE_EVENT,
		indexedFields.EventId,
		indexedFields.Channel,
		indexedFields.StartUt,
		indexedFields.StopUt,
		fullEventJson,
	)
	slog.Debug(fmt.Sprintf("Event result %v", err))
	return err
}

func (r *sqliteEpgEventRepository) GetRelevant(_ time.Time) ([]domain.EpgEvent, error) {
	rows, err := r.tx.QueryContext(r.ctx, QUERY_GET_RELEVANT_EVENTS)

	if err != nil {
		if err == sql.ErrNoRows {
			return []domain.EpgEvent{}, nil
		} else {
			slog.Error("failed to get events", "error", err)
			return nil, err
		}
	}
	defer rows.Close()

	var events []domain.EpgEvent
	for rows.Next() {
		var event domain.EpgEvent
		var eventContent []byte
		if err := rows.Scan(&event.EventId, &event.Channel, &event.StartUt, &event.StopUt, &eventContent); err != nil {
			return nil, err
		}
		jsonText := string(eventContent)
		event.Payload = &jsonText
		events = append(events, event)
	}

	return events, nil
}

func (r *sqliteEpgEventRepository) Delete(endsBefore time.Time) error {
	_, err := r.tx.ExecContext(
		r.ctx,
		QUERY_DELETE_EXPIRED_EVENTS,
		endsBefore.UnixMilli(),
	)
	return err
}

func (r *sqliteEpgEventRepository) DeleteByChannelId(channelId string) error {
	_, err := r.tx.ExecContext(
		r.ctx,
		QUERY_DELETE_BY_CHANNEL_ID,
		channelId,
	)
	return err
}
