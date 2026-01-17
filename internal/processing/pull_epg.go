package processing

import (
	"context"
	"database/sql"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"epg-aggregator/internal/domain"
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

	var channelIds []string
	for _, event := range events {
		channelIds = append(channelIds, event.Channel)
	}

	channelRepository := repository_sqlite.NewChannelRepository(ctx, tx)
	channels, err := channelRepository.GetByIds(channelIds)
	if err != nil {
		return "", err
	}

	xmltv := dataSetToXmlTV(events, channels)
	return xmltv, nil
}

func dataSetToXmlTV(events []domain.EpgEvent, channels []domain.EpgChannel) string {
	var tv domain.Tv

	for _, channel := range channels {
		tv.Channel = append(tv.Channel, domain.Channel{
			ID: channel.Id,
			DisplayName: []domain.DisplayName{
				{CharData: channel.Name},
			},
		})
	}

	for _, event := range events {
		tv.Programme = append(tv.Programme, domain.Programme{
			Channel: event.Channel,
			Start:   *millisToXmlTvTime(event.StartUt),
			Stop:    millisToXmlTvTime(event.StopUt),
		})
	}

	return ""
}

func millisToXmlTvTime(timestamp int64) *string {
	result := time.UnixMilli(timestamp).Format(timeFormat)
	return &result
}
