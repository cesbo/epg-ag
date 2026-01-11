package database

import (
	"context"
	httpapi "epg-aggregator/internal/transport/http/generated"
	"time"
)

type Repository interface {
	SaveEPGData(ctx context.Context, epgData httpapi.EpgData) error
	GetEPGData(ctx context.Context) ([]httpapi.EpgData, error)
	DeleteExpired(ctx context.Context, preserveAfter time.Time) error
}
