package ledger

// Debit 扣减指定用户可用余额。
func (s *Store) Debit(userID string, amount int64) (int64, bool) {
	if amount <= 0 {
		return 0, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.balances[userID] < amount {
		return s.balances[userID], false
	}
	s.balances[userID] -= amount
	return s.balances[userID], true
}
