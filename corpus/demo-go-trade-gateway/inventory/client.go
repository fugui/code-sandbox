package inventory

// Client 封装库存门面查询。
type Client struct {
	stock *Stock
}

// NewClient 构造库存客户端。
func NewClient(stock *Stock) *Client {
	return &Client{stock: stock}
}

// Reserve 代理调用库存预占。
func (c *Client) Reserve(skuID string, qty int) (int64, bool) {
	return c.stock.Reserve(skuID, qty)
}
