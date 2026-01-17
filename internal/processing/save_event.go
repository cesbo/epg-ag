package processing

import (
	"context"
	"database/sql"
	database_sqlite "epg-aggregator/internal/database/sqlite"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"epg-aggregator/internal/domain"
)

func ProcessEvent(ctx context.Context, tx *sql.Tx, event domain.EpgData, rawInput []byte) error {
	return database_sqlite.DoInTransaction(ctx, func(tx *sql.Tx) error {
		// Save all channels
		if event.Channels != nil {
			channelRepo := repository_sqlite.NewChannelRepository(ctx, tx)
			for _, channel := range *event.Channels {
				if err := channelRepo.Save(channel); err != nil {
					return err
				}
			}
		}

		// Save all events
		if event.Items != nil {
			eventRepo := repository_sqlite.NewEpgEventRepository(ctx, tx)
			for _, programme := range *event.Items {
				if err := eventRepo.Save(programme, rawInput); err != nil {
					return err
				}
			}
		}

		return nil
	})
}
