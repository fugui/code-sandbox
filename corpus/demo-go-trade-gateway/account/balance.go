package account

// QueryBalance 查询用户当前可用余额。
func (l *Ledger) QueryBalance(userID string) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.balances[userID]
}
