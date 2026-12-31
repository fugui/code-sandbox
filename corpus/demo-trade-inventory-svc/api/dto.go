package api

// StockDTO 描述库存预占/释放请求。
type StockDTO struct {
	SKUID    string `json:"sku_id"`
	Quantity int    `json:"quantity"`
}

// StockRespDTO 描述库存操作响应。
type StockRespDTO struct {
	OK             bool  `json:"ok"`
	UnitPriceCents int64 `json:"unit_price_cents"`
}
