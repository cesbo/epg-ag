package database

import (
	"context"
	"epg-aggregator/internal/domain"
	"time"
)

type EpgDataRepository interface {
	Save(ctx context.Context, epgData domain.EpgEvent) error
	GetAll(ctx context.Context) ([]domain.EpgEvent, error)
	DeleteExpired(ctx context.Context, preserveAfter time.Time) error
}
