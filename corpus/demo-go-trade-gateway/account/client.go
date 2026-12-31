package account

// Client 封装账本查询门面。
type Client struct {
	ledger *Ledger
}

// NewClient 构造账户客户端。
func NewClient(ledger *Ledger) *Client {
	return &Client{ledger: ledger}
}

// Available 返回用户余额。
func (c *Client) Available(userID string) int64 {
	return c.ledger.QueryBalance(userID)
}
