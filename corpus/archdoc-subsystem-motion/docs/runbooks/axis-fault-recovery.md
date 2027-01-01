---
id: "doc://motion/subsys/runbook-fault"
title: "伺服轴 Fault 故障联合排障手册"
layer: "subsystem"
subsystem: "motion"
doc_kind: "runbook"
status: "active"
owner: "wangsiyuan"
depends_on:
  - "doc://motion/subsys/state-machines"
  - "doc://motion/subsys/realtime-safety"
---

# 伺服轴 Fault 故障联合排障手册

## 1. 典型症状
- `MoveTo()` 返回 `false`，`AxisSnapshot.state` 持续处于 `Fault` 且 `velocity_mm_s == 0.0`。

## 2. 排查步骤
1. 检查是否触发 `EmergencyStop()` 急停信号或外部限位越界（默认区间 `[-150.0, 150.0] mm`）。
2. 核对 `config/runtime_config.yaml` 中 `cycle_ms`、`max_payload_bytes` 与 `calib_epsilon_mm` 参数是否合法。
3. 检查激光传感器帧长度是否超过 `FrameBuffer::kMaxFrameBytes`（`256` 字节）导致丢帧。
4. 确认原因消除后执行受控复位，再重新发起零偏标定验证误差 `< 1e-6 mm`。
