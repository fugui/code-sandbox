package commands

import "fmt"

// FormatOrderSummary 格式化订单查询摘要。
func FormatOrderSummary(orderID, status string) string {
	return fmt.Sprintf("order=%s status=%s", orderID, status)
}
