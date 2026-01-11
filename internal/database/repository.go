package database

import (
	"context"
	httpapi "epg-aggregator/internal/transport/http/generated"
	"time"
)

type EpgDataRepository interface {
	Save(ctx context.Context, epgData httpapi.EpgData) error
	GetAll(ctx context.Context) ([]httpapi.EpgData, error)
	DeleteExpired(ctx context.Context, preserveAfter time.Time) error
}
