package catalog

// DefaultCatalog 返回示例商品清单。
func DefaultCatalog() []SKU {
	return []SKU{
		{ID: "SKU-KB-01", Name: "机械键盘", PriceCents: 29900},
		{ID: "SKU-MON-02", Name: "4K 电竞显示器", PriceCents: 249900},
	}
}
