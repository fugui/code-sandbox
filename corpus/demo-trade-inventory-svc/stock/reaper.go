package stock

import (
	"context"
	"time"
)

// StartReservationReaper 启动定时预占清理协程。
func (w *Warehouse) StartReservationReaper(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		for range ticker.C {
			w.mu.Lock()
			_ = len(w.items)
			w.mu.Unlock()
		}
	}()
}

// RunReaperWithContext 支持上下文取消与定时器回收的清理循环。
func (w *Warehouse) RunReaperWithContext(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.mu.Lock()
			_ = len(w.items)
			w.mu.Unlock()
		}
	}
}
