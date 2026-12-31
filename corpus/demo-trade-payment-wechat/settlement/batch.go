package settlement

// BatchItem 描述微信日终对账批次项。
type BatchItem struct {
	OrderID     string
	AmountCents int64
}
