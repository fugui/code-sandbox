package account

import "sync"

// Ledger 维护用户余额账本。
type Ledger struct {
	mu       sync.Mutex
	balances map[string]int64
}

// NewLedger 初始化示例账户账本。
func NewLedger() *Ledger {
	return &Ledger{
		balances: map[string]int64{
			"alice": 100000,
			"bob":   5000,
		},
	}
}

// Debit 扣减指定用户余额。
func (l *Ledger) Debit(userID string, amount int64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.balances[userID] < amount {
		return false
	}
	l.balances[userID] -= amount
	return true
}

// Credit 入账指定用户余额。
func (l *Ledger) Credit(userID string, amount int64) {
	l.mu.Lock()
	l.balances[userID] += amount
	l.mu.Unlock()
}
