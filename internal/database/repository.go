package database

import (
	"epg-aggregator/internal/domain"
)

type EpgChannelRepository interface {
	Save(channel domain.EpgEventChannel) error
}

type EpgDataRepository interface {
	Save(epgEvent domain.EpgEvent, payload []byte) error
}
