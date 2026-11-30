package main

import (
	"container/list"
	"fmt"
	"time"
)

func main() {

	// LRU cache with a TTL
	// Get and Put both renew last accessed
	// Only Put refreshes TTL
	// Evicts once capacity is filled
	// Concurrency safe

	cache := New(2, 1*time.Minute, now)
	fmt.Println("Len: ", cache.Len())
	invalid, ok := cache.Get("invalid")

	fmt.Printf("Get Invalid: %s %v\n", invalid, ok)

	cache.Put("1", "value1")
	cache.Put("2", "value2")

	v1, ok := cache.Get("1")
	fmt.Printf("Get v1: %s %v\n", v1, ok)
	v2, ok := cache.Get("2")
	fmt.Printf("Get v2: %s %v\n", v2, ok)

	// this should push out 1:value1
	cache.Put("3", "value3")

	fmt.Printf("Len %d\n", cache.Len())

	v1Old, ok := cache.Get("1")
	fmt.Printf("Get v1 Old: %s %v\n", v1Old, ok)
	v3, ok := cache.Get("3")
	fmt.Printf("Get v3: %s %v\n", v3, ok)
}

func now() time.Time {
	return time.Now()
}

type item struct {
	value     string
	key       string
	createdAt time.Time
}

type Lru interface {
	Get(key string) (string, bool)
	Put(key string, value string)
	Len() int
}

type cache struct {
	cap int
	ttl time.Duration
	now func() time.Time

	mp  map[string]*list.Element
	lru *list.List
}

func New(capacity int, ttl time.Duration, now func() time.Time) Lru {
	return &cache{
		cap: capacity,
		now: now,
		ttl: ttl,
		mp:  make(map[string]*list.Element),
		lru: list.New(),
	}
}
func (c *cache) Get(key string) (string, bool) {
	el, ok := c.mp[key]
	if !ok {
		return "", false
	}

	// expired
	if c.now().Sub(el.Value.(item).createdAt) > c.ttl {
		c.lru.Remove(el)
		delete(c.mp, key)

		return "", false
	}

	// renew

	c.lru.MoveToFront(el)
	return el.Value.(item).value, true
}

func (c *cache) Put(key string, v string) {
	el, ok := c.mp[key]
	if ok {
		//renew existing
		el.Value = item{value: v, createdAt: c.now(), key: key}
		c.lru.MoveToFront(el)
	}

	i := item{value: v, createdAt: c.now(), key: key}
	c.mp[key] = c.lru.PushFront(i)

	if (len(c.mp)) > c.cap { // past capacity now
		// evict eldest
		oldest := c.lru.Back()
		val := c.lru.Remove(oldest)
		delete(c.mp, val.(item).key)
	}
}

func (c *cache) Len() int {
	return len(c.mp)
}
