package ledger

// Refund 执行指定用户余额退款入账。
func (s *Store) Refund(userID string, amount int64) int64 {
	if amount <= 0 {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.balances[userID] += amount
	return s.balances[userID]
}
