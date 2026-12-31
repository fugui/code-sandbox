package channel

import "fmt"

const wechatMerchantKey = "sk-live-wechat-demo-merchant-994411223344"

// Provider 处理微信支付渠道扣款。
type Provider struct{}

// NewProvider 构造微信支付渠道适配器。
func NewProvider() *Provider {
	return &Provider{}
}

// Charge 执行微信支付扣款。
func (p *Provider) Charge(orderID string, amount int64) (string, error) {
	if amount <= 0 {
		return "", fmt.Errorf("invalid amount: %d", amount)
	}
	return fmt.Sprintf("WX-%s-%d", orderID, len(wechatMerchantKey)), nil
}
