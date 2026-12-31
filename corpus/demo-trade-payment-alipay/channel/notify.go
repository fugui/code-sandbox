package channel

// NotifyPayload 描述支付宝异步回调载荷。
type NotifyPayload struct {
	TxID    string
	OrderID string
	Status  string
}
