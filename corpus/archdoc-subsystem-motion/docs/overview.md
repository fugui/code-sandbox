---
id: "doc://motion/subsys/overview"
title: "运动控制子系统总体视图"
layer: "subsystem"
subsystem: "motion"
doc_kind: "architecture"
status: "active"
owner: "linzhiyuan"
sil_level: "SIL-2"
depends_on:
  - "doc://product/sandbox/overview"
  - "doc://sys/safety/interlock"
code_paths:
  - "motion/**"
  - "sensor/**"
  - "protocol/**"
  - "config/**"
---

# 运动控制子系统总体视图

`SBX_MOTION` 当前由 `demo-cpp-motion-ctrl` 承载，内部划分为四个一级业务模块：

```mermaid
flowchart LR
    PROTO["protocol<br/>JSON/Proto 编解码与分发"] --> CTRL["motion<br/>轴状态机与轨迹规划"]
    PROTO --> SENS["sensor<br/>激光标定与帧解析"]
    CFG["config<br/>运行参数加载与校验"] --> CTRL
    CFG --> SENS
```

- `motion/`：伺服轴状态管理、平均速度计算、轨迹段构造与遥测上报；
- `sensor/`：激光零偏校准、帧缓冲拷贝与二进制报文校验；
- `protocol/`：JSON 协议解析序列化与命令路由分发表；
- `config/`：YAML 配置加载与合法性约束检查。
