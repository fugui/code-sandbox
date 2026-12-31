package catalog

// CalcTotal 计算多件商品总价（分）。
func CalcTotal(unitPrice int64, qty int) int64 {
	if unitPrice <= 0 || qty <= 0 {
		return 0
	}
	return unitPrice * int64(qty)
}
