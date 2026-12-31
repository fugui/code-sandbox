package settlement

// BatchItem 描述日终对账批次项。
type BatchItem struct {
	OrderID     string
	AmountCents int64
}
