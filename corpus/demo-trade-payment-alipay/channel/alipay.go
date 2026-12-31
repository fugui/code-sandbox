package channel

import (
	"fmt"
	"os"
)

// Provider 处理支付宝渠道扣款。
type Provider struct {
	merchantSecret string
}

// NewProvider 从环境变量安全读取支付宝商户凭据。
func NewProvider() *Provider {
	return &Provider{
		merchantSecret: os.Getenv("ALIPAY_MERCHANT_SECRET"),
	}
}

// Charge 执行支付宝渠道扣款。
func (p *Provider) Charge(orderID string, amount int64) (string, error) {
	if amount <= 0 {
		return "", fmt.Errorf("invalid amount: %d", amount)
	}
	return fmt.Sprintf("ALI-%s-%d", orderID, len(p.merchantSecret)), nil
}
