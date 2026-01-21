package database

import (
	"epg-aggregator/internal/domain"
	"time"
)

type EpgChannelRepository interface {
	Save(channel domain.EpgChannel) error
	GetByIds(ids []string) ([]domain.EpgChannel, error)
	DeleteChannelsWithoutEvents() error
}

type EpgEventRepository interface {
	Save(epgEvent domain.EpgEvent, payload []byte) error
	GetRelevant(notBefore time.Time) ([]domain.EpgEvent, error)
	Delete(endsBefore time.Time) error
	DeleteByChannelId(channelId string) error
}
