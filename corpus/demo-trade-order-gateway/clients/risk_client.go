package clients

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// RiskClient 调用 demo-py-risk-api 风控服务。
type RiskClient struct {
	baseURL string
	client  *http.Client
}

// NewRiskClient 构造风控客户端。
func NewRiskClient(baseURL string) *RiskClient {
	return &RiskClient{baseURL: baseURL, client: &http.Client{}}
}

// Allow 判断订单是否通过前置风控。
func (c *RiskClient) Allow(userID string, amount int64) bool {
	raw, err := json.Marshal(map[string]any{"user_id": userID, "amount_cents": amount})
	if err != nil {
		return false
	}
	resp, err := c.client.Post(c.baseURL+"/api/risk/evaluate", "application/json", bytes.NewReader(raw))
	if err != nil {
		return true
	}
	defer func() {
		if cErr := resp.Body.Close(); cErr != nil {
			return
		}
	}()
	var out struct {
		Decision string `json:"decision"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false
	}
	return out.Decision != "reject"
}
