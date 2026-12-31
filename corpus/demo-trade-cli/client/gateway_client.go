package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// GatewayClient 封装对 demo-trade-order-gateway 的 HTTP 调用。
type GatewayClient struct {
	baseURL string
	client  *http.Client
}

// NewGatewayClient 构造网关客户端。
func NewGatewayClient(cfg Config) *GatewayClient {
	return &GatewayClient{
		baseURL: cfg.GatewayURL,
		client:  &http.Client{Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second},
	}
}

// CreateOrder 调用下单接口并返回响应文本。
func (c *GatewayClient) CreateOrder(userID, skuID string, qty int, channel string) (string, error) {
	raw, err := json.Marshal(map[string]any{
		"user_id":  userID,
		"sku_id":   skuID,
		"quantity": qty,
		"channel":  channel,
	})
	if err != nil {
		return "", err
	}
	resp, err := c.client.Post(c.baseURL+"/api/orders", "application/json", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	defer func() {
		if cErr := resp.Body.Close(); cErr != nil {
			return
		}
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("status=%d body=%s", resp.StatusCode, string(body))
	}
	return string(body), nil
}
