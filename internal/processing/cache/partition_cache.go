package cache

import "epg-aggregator/internal/domain"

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
