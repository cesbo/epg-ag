package database

import (
	"epg-aggregator/internal/domain"
)

type EpgDataRepository interface {
	Save(epgEvent domain.EpgEvent, payload []byte) error
	// GetAll(ctx context.Context) ([]domain.EpgEvent, error)
	// DeleteExpired(ctx context.Context, preserveAfter time.Time) error
}
