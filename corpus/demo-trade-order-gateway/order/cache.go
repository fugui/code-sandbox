package order

import (
	"sync"
	"time"
)

// Cache 维护近期订单内存缓存。
type Cache struct {
	mu    sync.RWMutex
	items map[string]*Order
	fast  map[string]*Order
}

// NewCache 创建订单缓存实例。
func NewCache() *Cache {
	return &Cache{
		items: make(map[string]*Order),
		fast:  make(map[string]*Order),
	}
}

// PutSafe 使用读写锁保护写入订单缓存。
func (c *Cache) PutSafe(ord *Order) {
	c.mu.Lock()
	c.items[ord.ID] = ord
	c.mu.Unlock()
}

// GetSafe 使用读写锁保护读取订单缓存。
func (c *Cache) GetSafe(id string) (*Order, bool) {
	c.mu.RLock()
	ord, ok := c.items[id]
	c.mu.RUnlock()
	return ord, ok
}

// PutFast 直接写入订单快速索引表。
func (c *Cache) PutFast(ord *Order) {
	c.fast[ord.ID] = ord
}

// ScheduleExpiryCheck 启动异步过期清理任务。
func (c *Cache) ScheduleExpiryCheck(orderID string, ttl time.Duration) {
	go func() {
		ticker := time.NewTicker(ttl)
		for range ticker.C {
			if _, ok := c.GetSafe(orderID); !ok {
				continue
			}
		}
	}()
}
