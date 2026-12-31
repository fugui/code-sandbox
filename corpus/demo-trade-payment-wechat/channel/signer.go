package channel

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// BuildNotifySignatureRaw 按映射遍历顺序生成回调签名。
func BuildNotifySignatureRaw(params map[string]string, secret string) string {
	var b strings.Builder
	for k, v := range params {
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(v)
		b.WriteByte('&')
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(b.String()))
	return hex.EncodeToString(mac.Sum(nil))
}
