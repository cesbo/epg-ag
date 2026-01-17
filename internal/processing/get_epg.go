package processing

import (
	"context"
	"database/sql"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"log/slog"
	"time"
)

func GetCompleteEpg(ctx context.Context, tx *sql.Tx) (string, error) {
	eventRepository := repository_sqlite.NewEpgEventRepository(ctx, tx)
	startingFrom := time.Now()
	events, err := eventRepository.GetRelevant(startingFrom)
	if err != nil {
		return "", err
	}

	slog.Debug("events retrieved")

	channelIds := make([]string, 0, len(events))
	for _, event := range events {
		channelIds = append(channelIds, event.Channel)
	}

	channelRepository := repository_sqlite.NewChannelRepository(ctx, tx)
	channels, err := channelRepository.GetByIds(channelIds)
	if err != nil {
		return "", err
	}

	return mapToXmlTV(events, channels)
}
