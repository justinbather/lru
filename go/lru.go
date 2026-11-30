package lru

import (
	"container/list"
	"sync"
	"time"
)

/*
Least-Recently-Used (LRU) cache implementation with TTL
Supports concurrent read and write
Constant time read, write and eviction
*/
type Cache[K comparable, V any] interface {
	Get(key K) (V, bool)
	Put(key K, value V)
	Len() int
}

type entry[K comparable, V any] struct {
	value     V
	key       K
	createdAt time.Time
}

type lru[K comparable, V any] struct {
	mu  sync.Mutex
	cap int
	ttl time.Duration
	now func() time.Time

	mp map[K]*list.Element
	ll *list.List
}

func New[K comparable, V any](capacity int, ttl time.Duration) Cache[K, V] {
	return &lru[K, V]{
		cap: capacity,
		now: time.Now,
		ttl: ttl,
		mp:  make(map[K]*list.Element),
		ll:  list.New(),
	}
}

func (lru *lru[K, V]) Get(key K) (V, bool) {
	lru.mu.Lock()
	defer lru.mu.Unlock()
	var none V

	el, ok := lru.mp[key]
	if !ok {
		return none, false
	}

	// expired
	if lru.now().Sub(el.Value.(entry[K, V]).createdAt) > lru.ttl {
		lru.ll.Remove(el)
		delete(lru.mp, key)

		return none, false
	}

	// renew
	lru.ll.MoveToFront(el)
	return el.Value.(entry[K, V]).value, true
}

func (lru *lru[K, V]) Put(key K, value V) {
	el, ok := lru.mp[key]
	if ok {
		//renew on update
		el.Value = entry[K, V]{value: value, createdAt: lru.now(), key: key}
		lru.ll.MoveToFront(el)
	}

	i := entry[K, V]{value: value, createdAt: lru.now(), key: key}
	lru.mp[key] = lru.ll.PushFront(i)

	if (len(lru.mp)) > lru.cap {
		// evict eldest
		oldest := lru.ll.Back()
		val := lru.ll.Remove(oldest)
		delete(lru.mp, val.(entry[K, V]).key)
	}
}

func (lru *lru[K, V]) Len() int {
	return len(lru.mp)
}
