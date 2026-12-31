package commands

import (
	"fmt"

	"demo-trade-cli/client"
)

// PlaceSampleOrder 触发单笔示例下单。
func PlaceSampleOrder(gw *client.GatewayClient, userID, skuID string, qty int, channel string) string {
	out, err := gw.CreateOrder(userID, skuID, qty, channel)
	if err != nil {
		return fmt.Sprintf("order failed: %v", err)
	}
	return out
}
