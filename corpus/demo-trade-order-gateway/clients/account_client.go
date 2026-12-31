package clients

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// AccountClient 调用 demo-trade-account-svc。
type AccountClient struct {
	baseURL string
	client  *http.Client
}

// NewAccountClient 构造账户服务客户端。
func NewAccountClient(baseURL string) *AccountClient {
	return &AccountClient{baseURL: baseURL, client: &http.Client{}}
}

// Debit 发起余额扣减请求。
func (c *AccountClient) Debit(userID string, amount int64) bool {
	return c.postAction("/api/accounts/debit", map[string]any{"user_id": userID, "amount_cents": amount})
}

// Refund 发起余额退款请求。
func (c *AccountClient) Refund(userID string, amount int64) bool {
	return c.postAction("/api/accounts/refund", map[string]any{"user_id": userID, "amount_cents": amount})
}

func (c *AccountClient) postAction(path string, body any) bool {
	raw, err := json.Marshal(body)
	if err != nil {
		return false
	}
	resp, err := c.client.Post(c.baseURL+path, "application/json", bytes.NewReader(raw))
	if err != nil {
		return false
	}
	if err := resp.Body.Close(); err != nil {
		return false
	}
	return resp.StatusCode == http.StatusOK
}
