# AGENTS.md — 运动控制子系统导航（L2 子系统级）

本仓覆盖 `SBX_MOTION` 子系统（主服务仓 `demo-cpp-motion-ctrl`）。

## 1. 实时性与安全红线
- 伺服控制周期预算为 `10ms`，热路径严禁阻塞 I/O、无界内存分配与裸建未托管线程；
- 帧缓冲拷贝必须先做空指针与长度上界（`kMaxFrameBytes = 256`）双重校验；
- 任何涉及 `cJSON_Parse` / `cJSON_PrintUnformatted` / `cJSON_DetachItemFromObject` 的代码必须成对释放所有权。

## 2. 上游引用
- 全局安全联锁：`doc://sys/safety/interlock`
- 产品总体架构：`doc://product/sandbox/overview`
