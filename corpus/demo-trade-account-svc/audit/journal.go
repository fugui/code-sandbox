package audit

import "time"

// Entry 描述一条账本变动审计流水。
type Entry struct {
	UserID      string
	AmountCents int64
	Action      string
	At          time.Time
}

// NewEntry 构造审计流水记录。
func NewEntry(userID string, amount int64, action string) Entry {
	return Entry{UserID: userID, AmountCents: amount, Action: action, At: time.Now()}
}
