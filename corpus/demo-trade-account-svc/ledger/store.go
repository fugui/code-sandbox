package ledger

import "sync"

// Store 维护用户资金账户余额账本。
type Store struct {
	mu       sync.Mutex
	balances map[string]int64
}

// NewStore 初始化示例账户余额。
func NewStore() *Store {
	return &Store{
		balances: map[string]int64{
			"alice": 100000,
			"bob":   5000,
		},
	}
}

// Snapshot 返回当前余额浅拷贝快照。
func (s *Store) Snapshot() map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]int64, len(s.balances))
	for k, v := range s.balances {
		out[k] = v
	}
	return out
}
