# 支付宝支付渠道服务 (demo-trade-payment-alipay)

实现共享 `tradegw.payment.v1.PaymentService` 契约，负责支付宝渠道扣款与日终清结算上报。

- 默认端口：`:9104`
- 下游依赖：`demo-java-billing-svc (:9300)`
