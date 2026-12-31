package settlement

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// Client 向 demo-java-billing-svc 上报微信支付流水。
type Client struct {
	baseURL string
	client  *http.Client
}

// NewClient 构造清结算上报客户端。
func NewClient(baseURL string) *Client {
	return &Client{baseURL: baseURL, client: &http.Client{}}
}

// ReportCharge 上报单笔已支付流水。
func (c *Client) ReportCharge(orderID string, amount int64) bool {
	raw, err := json.Marshal(map[string]any{"order_id": orderID, "amount_cents": amount, "channel": "wechat"})
	if err != nil {
		return false
	}
	resp, err := c.client.Post(c.baseURL+"/api/billing/records", "application/json", bytes.NewReader(raw))
	if err != nil {
		return false
	}
	if err := resp.Body.Close(); err != nil {
		return false
	}
	return resp.StatusCode == http.StatusOK
}
