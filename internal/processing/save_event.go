package processing

import (
	"context"
	"database/sql"
	"encoding/json"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"epg-aggregator/internal/domain"
	"log/slog"
)

func ProcessEvent(ctx context.Context, tx *sql.Tx, indexedInput domain.EpgData, rawInput []byte) error {
	slog.Debug("entered event processing")

	jsonInput := make(map[string]any)
	if err := json.Unmarshal(rawInput, &jsonInput); err != nil {
		return err
	}

	slog.Debug("event processing - JSON is parsed")

	// Save all channels
	if indexedInput.Channels != nil {
		channelRepo := repository_sqlite.NewChannelRepository(ctx, tx)
		eventRepo := repository_sqlite.NewEpgEventRepository(ctx, tx)
		for _, channel := range *indexedInput.Channels {
			if err := channelRepo.Save(channel); err != nil {
				return err
			}
			if err := eventRepo.DeleteByChannelId(channel.Id); err != nil {
				return err
			}
		}
	}

	slog.Debug("event processing - Channels are processed")

	// Save all events
	if indexedInput.Items != nil && jsonInput["items"] != nil {
		eventRepo := repository_sqlite.NewEpgEventRepository(ctx, tx)

		for _, event := range *indexedInput.Items {
			jsonEvent := findItemInJson(jsonInput["items"].([]any), event.EventId)
			if err := eventRepo.Save(event, jsonEvent); err != nil {
				return err
			}
		}
	}

	slog.Debug("Events are processed")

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
