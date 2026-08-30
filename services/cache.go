package services

import (
	"sync"
	"time"
)

type CacheItem struct {
	Balance   float64
	Timestamp time.Time
}

type CacheService struct {
	store map[string]CacheItem
	mutex sync.RWMutex
}

func NewCacheService() *CacheService {
	return &CacheService{
		store: make(map[string]CacheItem),
	}
}

func (c *CacheService) Get(address string, ttl time.Duration) (float64, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	item, exists := c.store[address]
	if !exists {
		return 0, false
	}

	if time.Since(item.Timestamp) > ttl {
		return 0, false
	}

	return item.Balance, true
}

func (c *CacheService) Set(address string, balance float64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.store[address] = CacheItem{
		Balance:   balance,
		Timestamp: time.Now(),
	}
}
