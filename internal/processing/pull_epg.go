package processing

import (
	"context"
	"database/sql"
	"encoding/xml"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"epg-aggregator/internal/domain"
	"log/slog"
	"time"
)

const (
	timeFormat = "20060102150405"
)

func PullCompleteEpg(ctx context.Context, tx *sql.Tx) (string, error) {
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

	return dataSetToXmlTV(events, channels)
}

func dataSetToXmlTV(events []domain.EpgEvent, channels []domain.EpgChannel) (string, error) {
	var tv domain.Tv

	tv.Channel = make([]domain.Channel, 0, len(channels))
	for _, channel := range channels {
		tv.Channel = append(tv.Channel, domain.Channel{
			ID: channel.Id,
			DisplayName: []domain.DisplayName{
				{CharData: channel.Name},
			},
		})
	}

	tv.Programme = make([]domain.Programme, 0, len(events))
	for _, event := range events {
		tv.Programme = append(tv.Programme, domain.Programme{
			Channel: event.Channel,
			Start:   *millisToXmlTvTime(event.StartUt),
			Stop:    millisToXmlTvTime(event.StopUt),
		})
	}

	result, err := xml.Marshal(tv)
	return string(result), err
}

func millisToXmlTvTime(timestamp int64) *string {
	result := time.UnixMilli(timestamp).Format(timeFormat)
	return &result
}
