package inventory

// LockToken 描述库存预占凭证。
type LockToken struct {
	SKUID string
	Qty   int
}

// NewLockToken 构造预占凭证。
func NewLockToken(skuID string, qty int) LockToken {
	return LockToken{SKUID: skuID, Qty: qty}
}
