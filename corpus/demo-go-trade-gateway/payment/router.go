package payment

import "fmt"

// Provider 抽象支付渠道接口。
type Provider interface {
	Charge(orderID string, amount int64) (string, error)
}

// Router 按渠道名分发支付请求。
type Router struct {
	providers map[string]Provider
}

// NewRouter 构造内置双渠道支付路由器。
func NewRouter() *Router {
	return &Router{
		providers: map[string]Provider{
			"alipay": NewAlipayProvider(),
			"wechat": NewWechatProvider(),
		},
	}
}

// Charge 执行指定渠道扣款。
func (r *Router) Charge(channel, orderID string, amount int64) (string, error) {
	p, ok := r.providers[channel]
	if !ok {
		return "", fmt.Errorf("unsupported channel: %s", channel)
	}
	return p.Charge(orderID, amount)
}
