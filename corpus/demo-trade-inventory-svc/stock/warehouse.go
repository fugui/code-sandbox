package stock

import "sync"

type skuItem struct {
	price int64
	qty   int
}

// Warehouse 维护商品价格与可用库存。
type Warehouse struct {
	mu    sync.Mutex
	items map[string]*skuItem
}

// NewWarehouse 初始化示例库存数据。
func NewWarehouse() *Warehouse {
	return &Warehouse{
		items: map[string]*skuItem{
			"SKU-KB-01":  {price: 29900, qty: 10},
			"SKU-MON-02": {price: 249900, qty: 2},
		},
	}
}
