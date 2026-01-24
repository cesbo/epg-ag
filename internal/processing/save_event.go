package processing

import (
	"context"
	"database/sql"
	"encoding/json"
	"epg-aggregator/internal/database"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"epg-aggregator/internal/domain"
	"epg-aggregator/internal/processing/cache"
	"errors"
	"log/slog"
)

var (
	MissingChannelsError = errors.New("no channels data in input")

	partitionCache = cache.NewPartitionCache()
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

	data := map[string]domain.ChannelEventPartition{}
	for _, channel := range *indexedInput.Channels {
		data[channel.Id] = domain.ChannelEventPartition{
			Channel: channel,
		}
	}

	for _, event := range *indexedInput.Items {
		event.Payload = findItemInJson(jsonInput["items"].([]any), event.EventId)
		if entry, ok := data[event.Channel]; ok {
			entry.Events = append(entry.Events, event)
			data[event.Channel] = entry
		}
	}
	slog.Debug("Normalized map is", "data", data)

	channelRepo := repository_sqlite.NewChannelRepository(ctx, tx)
	eventRepo := repository_sqlite.NewEpgEventRepository(ctx, tx)
	for channelId, channelPartition := range data {
		if err := processDataOfChannel(channelRepo, eventRepo, channelId, channelPartition); err != nil {
			return err
		}
	}

	slog.Debug("All events are processed")
	return nil
}

func processDataOfChannel(
	channelRepo database.EpgChannelRepository,
	eventRepo database.EpgEventRepository,
	channelId string,
	partition domain.ChannelEventPartition,
) error {
	slog.Debug("processing - start", "channel", channelId)

	// TODO check if partition is cached
	if partitionCache.IsCached(partition) {
		slog.Debug("processing - channel data is cached, skip", "channel", channelId)
		return nil
	}

	if err := channelRepo.Save(partition.Channel); err != nil {
		return err
	}
	if err := eventRepo.DeleteByChannelId(partition.Channel.Id); err != nil {
		return err
	}

	slog.Debug("processing - channel saved", "channel", channelId)

	for _, event := range partition.Events {
		if err := eventRepo.Save(event, event.Payload); err != nil {
			return err
		}
	}

	partitionCache.Store(partition)
	slog.Debug("processing - events saved", "channel", channelId)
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
