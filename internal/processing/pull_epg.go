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

type completeEventDataSet struct {
	channels map[int64]domain.EpgEventChannel
	events   map[int64]domain.EpgEvent
}

func PullCompleteEpg(ctx context.Context, tx *sql.Tx) (string, error) {
	eventRepository := repository_sqlite.NewEpgEventRepository(ctx, tx)
	startingFrom := time.Now()
	events, err := eventRepository.GetRelevant(startingFrom)
	if err != nil {
		return "", err
	}

	dataset := aggregateEvents(events)
	xmltv := dataSetToXmlTV(dataset)
	return xmltv, nil
}

func aggregateEvents(allEvents []domain.EpgEvent) completeEventDataSet {
	var result completeEventDataSet
	// Aggregate channels
	// Aggregate events
	return result
}

func dataSetToXmlTV(dataset completeEventDataSet) string {
	var tv domain.Tv

	for _, channel := range dataset.channels {
		tv.Channel = append(tv.Channel, domain.Channel{
			ID: channel.Id,
			DisplayName: []domain.DisplayName{
				{CharData: channel.Name},
			},
		})
	}

	for _, event := range dataset.events {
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
