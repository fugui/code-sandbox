package commands

import (
	"fmt"

	"demo-trade-cli/client"
)

// RunBatch 交替发起多笔双渠道示例下单。
func RunBatch(gw *client.GatewayClient, count int) string {
	okCount := 0
	for i := 0; i < count; i++ {
		ch := "alipay"
		if i%2 == 1 {
			ch = "wechat"
		}
		if _, err := gw.CreateOrder("alice", "SKU-KB-01", 1, ch); err == nil {
			okCount++
		}
	}
	return fmt.Sprintf("batch completed: %d/%d succeeded", okCount, count)
}
