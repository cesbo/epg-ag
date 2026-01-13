package processing

import (
	"context"
	"database/sql"
	database_sqlite "epg-aggregator/internal/database/sqlite"
	"epg-aggregator/internal/domain"
)

func ProcessEvent(ctx context.Context, event domain.EpgEvent, rawInput []byte) error {
	return database_sqlite.DoInTransaction(ctx, func(tx *sql.Tx) error {
		repository := database_sqlite.NewEpgDataRepository(ctx, tx)
		return repository.Save(event, rawInput)
	})
}
