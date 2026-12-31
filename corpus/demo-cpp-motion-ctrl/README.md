# 精密运动控制核心服务 (demo-cpp-motion-ctrl)

负责多轴伺服轨迹规划、激光传感器帧采集与标定、JSON/Protobuf 指令路由以及运行参数加载。

## 目录结构

- `motion/`：轴状态机、梯形速度轨迹规划与遥测后台上报
- `sensor/`：激光零偏标定、帧缓冲管理与二进制报文解析
- `protocol/`：JSON 协议编解码、命令分发表与跨模块路由
- `config/`：YAML 运行配置加载与范围校验
- `pg/`：对外 RPC 接口 Protobuf 定义
- `docs/`：历史设计文档存档
- `tests/`：核心组件单元测试
