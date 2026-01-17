package processing

import (
	"context"
	"database/sql"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"epg-aggregator/internal/domain"
	"log/slog"
)

func ProcessEvent(ctx context.Context, tx *sql.Tx, event domain.EpgData, rawInput []byte) error {
	slog.Debug("Entered event processing")
	// Save all channels
	if event.Channels != nil {
		channelRepo := repository_sqlite.NewChannelRepository(ctx, tx)
		for _, channel := range *event.Channels {
			if err := channelRepo.Save(channel); err != nil {
				return err
			}
		}
	}

	slog.Debug("Channels are processed")

	// Save all events
	if event.Items != nil {
		eventRepo := repository_sqlite.NewEpgEventRepository(ctx, tx)
		for _, programme := range *event.Items {
			if err := eventRepo.Save(programme, rawInput); err != nil {
				return err
			}
		}
	}

	slog.Debug("Events are processed")

	return nil
}
