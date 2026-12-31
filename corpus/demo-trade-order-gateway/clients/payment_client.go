package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// PaymentClient 按渠道分发至支付宝或微信支付服务。
type PaymentClient struct {
	alipayURL string
	wechatURL string
	client    *http.Client
}

// NewPaymentClient 构造双渠道支付客户端。
func NewPaymentClient(alipayURL, wechatURL string) *PaymentClient {
	return &PaymentClient{alipayURL: alipayURL, wechatURL: wechatURL, client: &http.Client{}}
}

// Charge 调用对应渠道执行扣款。
func (c *PaymentClient) Charge(channel, orderID string, amount int64) (string, error) {
	base := ""
	switch channel {
	case "alipay":
		base = c.alipayURL
	case "wechat":
		base = c.wechatURL
	default:
		return "", fmt.Errorf("unsupported payment channel: %s", channel)
	}
	raw, err := json.Marshal(map[string]any{"order_id": orderID, "amount_cents": amount, "channel": channel})
	if err != nil {
		return "", err
	}
	resp, err := c.client.Post(base+"/api/payments/charge", "application/json", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	defer func() {
		if cErr := resp.Body.Close(); cErr != nil {
			return
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("payment failed with status %d", resp.StatusCode)
	}
	var out struct {
		TxID string `json:"tx_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return out.TxID, nil
}
