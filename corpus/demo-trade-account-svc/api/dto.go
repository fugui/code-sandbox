package api

// BalanceChangeDTO 描述扣款/退款入参。
type BalanceChangeDTO struct {
	UserID      string `json:"user_id"`
	AmountCents int64  `json:"amount_cents"`
}

// BalanceRespDTO 描述变动结果。
type BalanceRespDTO struct {
	OK           bool  `json:"ok"`
	BalanceCents int64 `json:"balance_cents"`
}
