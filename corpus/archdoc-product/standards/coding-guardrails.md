---
id: "doc://product/sandbox/coding-guardrails"
title: "产品级编码与契约护栏规范"
layer: "system"
subsystem: "product-sandbox"
doc_kind: "standard"
status: "active"
owner: "zhangmingyuan"
depends_on:
  - "doc://sys/safety/interlock"
---

# 产品级编码与契约护栏规范

1. **资源与并发安全**：Go 后台协程必须绑定 `context.Context` 并在退出时 `ticker.Stop()`；共享 `map` 写入须受 `sync.RWMutex` / `sync.Mutex` 保护。
2. **确定性计算**：跨系统摘要、验签与日终对账导出在遍历无序集合前须显式排序键名。
3. **数值精度**：C++ 与 Python 业务阈值比较禁止直接对浮点累加结果使用 `==` / `!=`，须使用容差函数。
4. **凭据与注入防护**：SQL 查询统一使用参数化绑定；第三方商户密钥必须来自环境变量或密钥管理系统。
5. **单元测试有效性**：禁止空测试、永真断言及条件提前退出跳过校验。
