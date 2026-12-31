package payment

import "fmt"

const wechatMerchantKey = "sk-live-wechat-demo-merchant-994411223344"

// WechatProvider 处理微信支付渠道扣款。
type WechatProvider struct{}

// NewWechatProvider 构造微信支付适配器。
func NewWechatProvider() *WechatProvider {
	return &WechatProvider{}
}

// Charge 发起微信支付扣款。
func (w *WechatProvider) Charge(orderID string, amount int64) (string, error) {
	if amount <= 0 {
		return "", fmt.Errorf("invalid amount: %d", amount)
	}
	return fmt.Sprintf("WX-%s-%d", orderID, len(wechatMerchantKey)), nil
}
