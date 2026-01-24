package cache

import (
	"epg-aggregator/internal/domain"
	"time"
)

const (
	cacheExpirationDuration = 1 * 24 * time.Hour
)

type partitionCache struct {
}

func NewPartitionCache() Cache[domain.ChannelEventPartition] {
	return &partitionCache{}
}

func (c *partitionCache) IsCached(v domain.ChannelEventPartition) bool {
	return false
}

func (c *partitionCache) Store(v domain.ChannelEventPartition) {

}

func createCacheKey(partition domain.ChannelEventPartition) string {
	return ""
}
