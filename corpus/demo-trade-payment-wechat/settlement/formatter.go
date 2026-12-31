package settlement

import (
	"fmt"
	"strings"
)

// FormatBatch 格式化微信日终批次记录。
func FormatBatch(items []BatchItem) string {
	var b strings.Builder
	for _, it := range items {
		fmt.Fprintf(&b, "wechat|%s|%d\n", it.OrderID, it.AmountCents)
	}
	return b.String()
}
