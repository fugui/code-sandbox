package clients

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// InventoryClient 调用 demo-trade-inventory-svc。
type InventoryClient struct {
	baseURL string
	client  *http.Client
}

// NewInventoryClient 构造库存服务客户端。
func NewInventoryClient(baseURL string) *InventoryClient {
	return &InventoryClient{baseURL: baseURL, client: &http.Client{}}
}

// Reserve 预占商品库存并返回单价（分）。
func (c *InventoryClient) Reserve(skuID string, qty int) (int64, bool) {
	raw, err := json.Marshal(map[string]any{"sku_id": skuID, "quantity": qty})
	if err != nil {
		return 0, false
	}
	resp, err := c.client.Post(c.baseURL+"/api/inventory/reserve", "application/json", bytes.NewReader(raw))
	if err != nil {
		return 0, false
	}
	defer func() {
		if cErr := resp.Body.Close(); cErr != nil {
			return
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return 0, false
	}
	var out struct {
		UnitPriceCents int64 `json:"unit_price_cents"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, false
	}
	return out.UnitPriceCents, true
}

// Release 释放预占库存。
func (c *InventoryClient) Release(skuID string, qty int) bool {
	raw, err := json.Marshal(map[string]any{"sku_id": skuID, "quantity": qty})
	if err != nil {
		return false
	}
	resp, err := c.client.Post(c.baseURL+"/api/inventory/release", "application/json", bytes.NewReader(raw))
	if err != nil {
		return false
	}
	if err := resp.Body.Close(); err != nil {
		return false
	}
	return resp.StatusCode == http.StatusOK
}
