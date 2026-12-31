package stock

// Reserve 预占商品库存并返回单价（分）。
func (w *Warehouse) Reserve(skuID string, qty int) (int64, bool) {
	if qty <= 0 {
		return 0, false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	it, ok := w.items[skuID]
	if !ok || it.qty < qty {
		return 0, false
	}
	it.qty -= qty
	return it.price, true
}

// Release 释放预占库存。
func (w *Warehouse) Release(skuID string, qty int) {
	if qty <= 0 {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if it, ok := w.items[skuID]; ok {
		it.qty += qty
	}
}
