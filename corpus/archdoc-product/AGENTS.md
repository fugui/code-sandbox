# AGENTS.md — 产品域架构导航（L1.5 产品级）

本仓覆盖 `CODE_SANDBOX` 产品下全部跨子系统设计资产，是 `SBX_TRADE` 与 `SBX_RISK` 的默认继承文档仓。

## 1. 维护边界
- 仅记录跨服务、跨子系统的协作流程、共享契约约束与产品级规范；
- 单个服务的内部实现细节应沉淀至对应业务仓 `docs/`，避免重复抄写。

## 2. 跨仓约束
- 支付渠道契约变更须同时评估 `demo-trade-payment-alipay` 与 `demo-trade-payment-wechat` 两个实现仓；
- 引用上游整机安全红线时使用 `doc://sys/safety/interlock`。
