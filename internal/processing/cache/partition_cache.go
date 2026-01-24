package cache

import (
	"bytes"
	"crypto/sha512"
	"encoding/gob"
	"encoding/hex"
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

type hashType = string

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
	return incomingKey != "" && incomingKey == currentKey.Data().(hashType)
}

func (c *partitionCache) Store(v domain.ChannelEventPartition) {
	slog.Debug("storing partition", "channel", v.Channel.Id)
	key := createCacheKey(v)
	c.cache.Add(v.Channel.Id, cacheExpirationDuration, key)
}

func createCacheKey(partition domain.ChannelEventPartition) hashType {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(partition); err != nil {
		return ""
	}

	hash := sha512.Sum512(buf.Bytes())
	return hex.EncodeToString(hash[:])
}
