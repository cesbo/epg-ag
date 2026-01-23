package processing

import (
	"context"
	"database/sql"
	"encoding/json"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"epg-aggregator/internal/domain"
	"errors"
	"log/slog"
)

type channelEventBundle struct {
	channel domain.EpgChannel
	events  []domain.EpgEvent
}

type groupedData = map[string]channelEventBundle

var (
	MissingChannelsError = errors.New("no channels data in input")
)

func ProcessEvent(ctx context.Context, tx *sql.Tx, indexedInput domain.EpgData, rawInput []byte) error {
	slog.Debug("entered event processing")

	jsonInput := make(map[string]any)
	if err := json.Unmarshal(rawInput, &jsonInput); err != nil {
		return err
	}

	slog.Debug("event processing - JSON is parsed")

	if indexedInput.Channels == nil || len(*indexedInput.Channels) == 0 {
		return MissingChannelsError
	}

	data := groupedData{}
	for _, channel := range *indexedInput.Channels {
		data[channel.Id] = channelEventBundle{
			channel: channel,
		}
	}

	for _, event := range *indexedInput.Items {
		event.Payload = findItemInJson(jsonInput["items"].([]any), event.EventId)
		if entry, ok := data[event.Channel]; ok {
			entry.events = append(entry.events, event)
			data[event.Channel] = entry
		}
	}
	slog.Debug("Normalized map is", "data", data)

	channelRepo := repository_sqlite.NewChannelRepository(ctx, tx)
	eventRepo := repository_sqlite.NewEpgEventRepository(ctx, tx)
	for channelId, channelPartition := range data {
		slog.Debug("processing - start", "channel", channelId)
		channel := channelPartition.channel
		if err := channelRepo.Save(channel); err != nil {
			return err
		}
		if err := eventRepo.DeleteByChannelId(channel.Id); err != nil {
			return err
		}

		slog.Debug("processing - channel saved", "channel", channelId)

		for _, event := range channelPartition.events {
			if err := eventRepo.Save(event, event.Payload); err != nil {
				return err
			}
		}

		slog.Debug("processing - events saved", "channel", channelId)
	}

	slog.Debug("All events are processed")
	return nil
}

func findItemInJson(items []any, eventId int64) []byte {
	var foundItem map[string]any = nil
	for _, item := range items {
		// float64 because it is how golang parses json numbers
		if item.(map[string]any)["event_id"].(float64) == float64(eventId) {
			foundItem = item.(map[string]any)
		}
	}

	if foundItem == nil {
		slog.Debug("item not found", "items", items, "event id", eventId)
		return []byte{}
	}

	jsonItem, err := json.Marshal(foundItem)
	if err != nil {
		slog.Error("failed to extract JSON event for persisting, skip", "event", jsonItem)
		return []byte{}
	}

	return jsonItem
}
