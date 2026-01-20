package processing

import (
	"context"
	"database/sql"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"log/slog"
	"sort"
	"time"
)

func GetCompleteEpg(ctx context.Context, tx *sql.Tx) (string, error) {
	slog.Debug("trying to collect xmltv")
	eventRepository := repository_sqlite.NewEpgEventRepository(ctx, tx)
	events, err := eventRepository.GetRelevant(time.Now())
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

	slog.Debug("channels retrieved")

	sort.Slice(events, func(i, j int) bool {
		return events[i].StartUt < events[j].StartUt
	})
	sort.Slice(channels, func(i, j int) bool {
		return channels[i].Id < channels[j].Id
	})

	return mapToXmlTV(events, channels)
}
