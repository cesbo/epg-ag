package database

import (
	"epg-aggregator/internal/domain"
	"time"
)

type EpgChannelRepository interface {
	Save(channel domain.EpgEventChannel) error
}

type EpgEventRepository interface {
	Save(epgEvent domain.EpgEvent, payload []byte) error
	GetRelevant(notBefore time.Time) ([]domain.EpgEvent, error)
}
