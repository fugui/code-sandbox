# 产品级架构文档仓 (`archdoc-product`)

绑定 `CODE_SANDBOX` 产品节点，承载跨子系统端到端业务流程、通用编码护栏与产品级 ADR。当子系统未显式绑定独立子系统文档仓（如 `SBX_TRADE` / `SBX_RISK`）时，将沿架构树自动向上继承本仓。

## 目录结构

- `AGENTS.md`：产品域 AI 导航指引
- `architecture/`：产品总览与跨子系统交易链路时序图
- `standards/`：产品级编码与契约护栏
- `adr/`：产品级架构决策记录
