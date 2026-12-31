package settlement

import (
	"fmt"
	"strings"
)

// FormatBatch 格式化支付宝日终批次记录。
func FormatBatch(items []BatchItem) string {
	var b strings.Builder
	for _, it := range items {
		fmt.Fprintf(&b, "alipay|%s|%d\n", it.OrderID, it.AmountCents)
	}
	return b.String()
}
