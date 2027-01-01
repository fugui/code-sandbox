---
id: "doc://motion/subsys/realtime-safety"
title: "运动控制实时性与内存安全红线"
layer: "subsystem"
subsystem: "motion"
doc_kind: "standard"
status: "active"
owner: "linzhiyuan"
sil_level: "SIL-2"
depends_on:
  - "doc://sys/safety/interlock"
  - "doc://motion/subsys/state-machines"
---

# 运动控制实时性与内存安全红线

1. **控制周期预算**：单周期上限 `10ms`（`config/runtime_config.yaml` 中 `cycle_ms: 10`）。
2. **数值与除零防御**：轨迹规划中所有除以 `duration_ms` 或 `interval_ms` 的计算必须前置 `> 0` 校验。
3. **浮点容差比较**：激光标定位置比较统一使用 `std::fabs(measured - expected) < 1e-6`，禁止直接 `==` 判定收敛。
4. **资源所有权**：后台遥测线程必须通过 RAII 包装确保析构 `join()`；文件句柄与动态缓冲优先使用 `std::unique_ptr`。
