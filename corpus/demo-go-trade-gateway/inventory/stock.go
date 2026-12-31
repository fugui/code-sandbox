package inventory

import "sync"

type item struct {
	price int64
	qty   int
}

// Stock 维护商品价格与库存。
type Stock struct {
	mu    sync.Mutex
	items map[string]*item
}

// NewStock 初始化示例商品库存。
func NewStock() *Stock {
	return &Stock{
		items: map[string]*item{
			"SKU-KB-01":  {price: 29900, qty: 10},
			"SKU-MON-02": {price: 249900, qty: 2},
		},
	}
}

// Reserve 预占库存并返回单价。
func (s *Stock) Reserve(skuID string, qty int) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[skuID]
	if !ok || it.qty < qty {
		return 0, false
	}
	it.qty -= qty
	return it.price, true
}

// Release 释放预占库存。
func (s *Stock) Release(skuID string, qty int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if it, ok := s.items[skuID]; ok {
		it.qty += qty
	}
}
