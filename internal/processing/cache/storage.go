package cache

type Cache[T any] interface {
	IsCached(v T) bool
	Store(v T)
}
