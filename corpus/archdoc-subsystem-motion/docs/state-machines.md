---
id: "doc://motion/subsys/state-machines"
title: "伺服轴状态机规范"
layer: "subsystem"
subsystem: "motion"
doc_kind: "architecture"
status: "active"
owner: "chenxinghe"
sil_level: "SIL-2"
depends_on:
  - "doc://motion/subsys/overview"
code_paths:
  - "motion/axis_controller.hpp"
  - "motion/axis_controller.cpp"
---

# 伺服轴状态机规范

```mermaid
stateDiagram-v2
    [*] --> Idle
    Idle --> Moving: MoveTo() 限位校验通过
    Moving --> Idle: 到位完成
    Idle --> Homing: HomeAll() 触发
    Homing --> Idle: 回零完成
    Idle --> Fault: EmergencyStop()
    Moving --> Fault: EmergencyStop()
    Homing --> Fault: EmergencyStop()
    Fault --> Idle: 人工复位并复检
```

## 状态不变量

- `Fault` 状态下必须拒绝所有 `MoveTo()` 指令，并将速度清零；
- 仅限位区间 `[min_mm, max_mm]` 内的目标位置允许进入 `Moving` 状态。
