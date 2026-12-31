package audit

import (
	"fmt"
	"sort"
	"strings"
)

// BuildRawBalanceDigest 基于余额映射拼接对账摘要。
func BuildRawBalanceDigest(balances map[string]int64) string {
	var b strings.Builder
	for userID, bal := range balances {
		fmt.Fprintf(&b, "%s=%d;", userID, bal)
	}
	return b.String()
}

// BuildCanonicalBalanceDigest 先排序用户键名再生成稳定余额摘要。
func BuildCanonicalBalanceDigest(balances map[string]int64) string {
	keys := make([]string, 0, len(balances))
	for k := range balances {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%d;", k, balances[k])
	}
	return b.String()
}
