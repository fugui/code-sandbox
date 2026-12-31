package channel

// NotifyPayload 描述微信支付异步通知载荷。
type NotifyPayload struct {
	TxID    string
	OrderID string
	Status  string
}
