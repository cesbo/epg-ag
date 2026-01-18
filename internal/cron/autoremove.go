package cron

import (
	"context"
	"database/sql"
	database_sqlite "epg-aggregator/internal/database/sqlite"
	repository_sqlite "epg-aggregator/internal/database/sqlite/repository"
	"log/slog"
	"time"
)

const (
	autoremoveWindow = 24 * time.Hour
)

func RepeatAutoremoveTask(expirationWindow time.Duration) {
	for {
		time.Sleep(autoremoveWindow)
		slog.Info("autoremove task is triggered")
		err := dbAutoremoveRoutine(expirationWindow)
		if err == nil {
			slog.Info("autoremove task is completed")
		} else {
			slog.Error("autoremove task have failed to complete", "error", err)
		}
	}
}

func dbAutoremoveRoutine(expirationWindow time.Duration) error {
	ctx := context.Background()
	ctx.Done()
	return database_sqlite.DoInTransaction(ctx, func(tx *sql.Tx) error {
		eventRepo := repository_sqlite.NewEpgEventRepository(ctx, tx)
		timeOfInterest := time.Now().Add(-expirationWindow)
		if err := eventRepo.Delete(timeOfInterest); err != nil {
			return err
		}

		channelRepo := repository_sqlite.NewChannelRepository(ctx, tx)
		if err := channelRepo.DeleteChannelsWithoutEvents(); err != nil {
			return err
		}

		return database_sqlite.Vacuum(ctx)
	})
}
