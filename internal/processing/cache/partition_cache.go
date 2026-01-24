package cache

import (
	"epg-aggregator/internal/domain"
	"log/slog"
	"time"

	"github.com/muesli/cache2go"
)

const (
	cacheExpirationDuration = 1 * 24 * time.Hour
)

type partitionCache struct {
	cache *cache2go.CacheTable
}

func NewPartitionCache() Cache[domain.ChannelEventPartition] {
	return &partitionCache{
		cache: cache2go.Cache("events-channels"),
	}
}

func (c *partitionCache) IsCached(v domain.ChannelEventPartition) bool {
	currentKey, err := c.cache.Value(v.Channel.Id)
	if err != nil {
		return false
	}

	incomingKey := createCacheKey(v)
	return incomingKey == currentKey.Data().(string)
}

func (c *partitionCache) Store(v domain.ChannelEventPartition) {
	slog.Debug("storing partition", "channel", v.Channel.Id)
	key := createCacheKey(v)
	c.cache.Add(v.Channel.Id, cacheExpirationDuration, key)
}

func createCacheKey(partition domain.ChannelEventPartition) string {
	// TODO реализовать хэш функцию
	return partition.Channel.Name
}
