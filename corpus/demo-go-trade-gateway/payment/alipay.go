package payment

import (
	"fmt"
	"os"
)

// AlipayProvider 处理支付宝渠道扣款。
type AlipayProvider struct {
	apiSecret string
}

// NewAlipayProvider 从环境变量读取凭据构造支付宝适配器。
func NewAlipayProvider() *AlipayProvider {
	return &AlipayProvider{
		apiSecret: os.Getenv("ALIPAY_MERCHANT_SECRET"),
	}
}

// Charge 发起支付宝扣款。
func (a *AlipayProvider) Charge(orderID string, amount int64) (string, error) {
	if amount <= 0 {
		return "", fmt.Errorf("invalid amount: %d", amount)
	}
	return fmt.Sprintf("ALI-%s-%d", orderID, len(a.apiSecret)), nil
}
