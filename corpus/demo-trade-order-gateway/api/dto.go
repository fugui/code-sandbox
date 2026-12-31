package api

// CreateOrderDTO 描述下单请求载荷。
type CreateOrderDTO struct {
	UserID   string `json:"user_id"`
	SKUID    string `json:"sku_id"`
	Quantity int    `json:"quantity"`
	Channel  string `json:"channel"`
}

// OrderResponseDTO 描述下单响应载荷。
type OrderResponseDTO struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
	TxID    string `json:"tx_id"`
}
