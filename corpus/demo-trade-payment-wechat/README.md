# 微信支付渠道服务 (demo-trade-payment-wechat)

实现共享 `tradegw.payment.v1.PaymentService` 契约，负责微信支付渠道扣款与日终清结算上报。

- 默认端口：`:9105`
- 下游依赖：`demo-java-billing-svc (:9300)`
