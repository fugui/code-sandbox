package audit

import (
	"fmt"
	"strings"
)

// FormatEntries 格式化审计流水为文本行。
func FormatEntries(entries []Entry) string {
	var b strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&b, "%s|%s|%d\n", e.UserID, e.Action, e.AmountCents)
	}
	return b.String()
}
