package api

// ChargeDTO 描述微信扣款请求载荷。
type ChargeDTO struct {
	OrderID     string `json:"order_id"`
	AmountCents int64  `json:"amount_cents"`
	Channel     string `json:"channel"`
}

// ChargeRespDTO 描述微信扣款响应载荷。
type ChargeRespDTO struct {
	TxID string `json:"tx_id"`
	Paid bool   `json:"paid"`
}
