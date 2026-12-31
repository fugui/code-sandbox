# 交易订单编排网关 (demo-trade-order-gateway)

负责订单主流程编排、风控前置评分、库存预占、账户扣款与双渠道支付路由。

- 默认端口：`:9100`
- 下游依赖：`demo-trade-account-svc (:9102)`、`demo-trade-inventory-svc (:9103)`、`demo-trade-payment-alipay (:9104)`、`demo-trade-payment-wechat (:9105)`、`demo-py-risk-api (:9200)`
