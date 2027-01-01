package corpus

import (
	"embed"
	"io/fs"
	"path"
	"strings"
)

// Files 嵌入全部 12 个靶场仓源码树（9 个业务微服务仓 + 3 个联邦架构文档仓）。
//
//go:embed all:demo-cpp-motion-ctrl all:demo-trade-order-gateway all:demo-py-risk-api all:demo-java-billing-svc all:demo-trade-account-svc all:demo-trade-inventory-svc all:demo-trade-payment-alipay all:demo-trade-payment-wechat all:demo-trade-cli all:archdoc-system all:archdoc-product all:archdoc-subsystem-motion
var Files embed.FS

// RepoSpec 描述单个内置靶场仓的固定元数据。
type RepoSpec struct {
	ProjectID    int64
	Name         string
	Namespace    string
	DefaultLang  string
	SubsystemKey string
	Description  string
	Modules      []string
	// NonCompliantBranchDemo 标识是否在初始化时预置已合并/未合并陈旧分支（供 code-pipeline 合规巡检演练）
	NonCompliantBranchDemo bool
	// IsDocRepo 标识是否为纯文档仓（docs_only，绑定至 archdoc_scope_doc_repos）
	IsDocRepo     bool
	DocScopeLevel string // system | product | subsystem
}

// Repos 返回 12 个内置靶场仓的固定清单（9 业务仓 + 3 联邦文档仓）。
func Repos() []RepoSpec {
	return []RepoSpec{
		{
			ProjectID:    1001,
			Name:         "demo-cpp-motion-ctrl",
			Namespace:    "sandbox",
			DefaultLang:  "C++",
			SubsystemKey: "SBX_MOTION",
			Description:  "精密运动控制核心服务（C++17 / cJSON / Protobuf）",
			Modules:      []string{"motion", "sensor", "protocol", "config"},
		},
		{
			ProjectID:              1002,
			Name:                   "demo-trade-order-gateway",
			Namespace:              "sandbox",
			DefaultLang:            "Go",
			SubsystemKey:           "SBX_TRADE",
			Description:            "交易订单编排网关（Go / 下游聚合 / 非合规反例）",
			Modules:                []string{"order", "clients", "api"},
			NonCompliantBranchDemo: true,
		},
		{
			ProjectID:    1003,
			Name:         "demo-py-risk-api",
			Namespace:    "sandbox",
			DefaultLang:  "Python",
			SubsystemKey: "SBX_RISK",
			Description:  "交易风控评分引擎（Python / 规则阈值 / 审计存储）",
			Modules:      []string{"rules", "scoring", "storage", "api"},
		},
		{
			ProjectID:    1004,
			Name:         "demo-java-billing-svc",
			Namespace:    "sandbox",
			DefaultLang:  "Java",
			SubsystemKey: "SBX_TRADE",
			Description:  "清结算对账服务（Java / Maven / 批次核对）",
			Modules:      []string{"src/main/java/com/sandbox/billing/controller", "src/main/java/com/sandbox/billing/service", "src/main/java/com/sandbox/billing/reconcile"},
		},
		{
			ProjectID:    1005,
			Name:         "demo-trade-account-svc",
			Namespace:    "sandbox",
			DefaultLang:  "Go",
			SubsystemKey: "SBX_TRADE",
			Description:  "用户账户资产服务（Go / 账本扣款退款 / 对账摘要）",
			Modules:      []string{"ledger", "audit", "api"},
		},
		{
			ProjectID:    1006,
			Name:         "demo-trade-inventory-svc",
			Namespace:    "sandbox",
			DefaultLang:  "Go",
			SubsystemKey: "SBX_TRADE",
			Description:  "商品库存履约服务（Go / 库存预占释放 / 过期回收）",
			Modules:      []string{"stock", "catalog", "api"},
		},
		{
			ProjectID:    1007,
			Name:         "demo-trade-payment-alipay",
			Namespace:    "sandbox",
			DefaultLang:  "Go",
			SubsystemKey: "SBX_TRADE",
			Description:  "支付宝支付渠道服务（Go / 实现共享 payment.proto）",
			Modules:      []string{"channel", "settlement", "api"},
		},
		{
			ProjectID:              1008,
			Name:                   "demo-trade-payment-wechat",
			Namespace:              "sandbox",
			DefaultLang:            "Go",
			SubsystemKey:           "SBX_TRADE",
			Description:            "微信支付渠道服务（Go / 实现共享 payment.proto / 非合规反例）",
			Modules:                []string{"channel", "settlement", "api"},
			NonCompliantBranchDemo: true,
		},
		{
			ProjectID:    1009,
			Name:         "demo-trade-cli",
			Namespace:    "sandbox",
			DefaultLang:  "Go",
			SubsystemKey: "SBX_TRADE",
			Description:  "交易终端客户端（Go / 上游调用 order-gateway）",
			Modules:      []string{"commands", "client"},
		},
		{
			ProjectID:     1101,
			Name:          "archdoc-system",
			Namespace:     "sandbox",
			DefaultLang:   "Markdown",
			SubsystemKey:  "",
			Description:   "系统级顶层架构文档仓（catalog/glossary/安全红线/Release Manifest）",
			IsDocRepo:     true,
			DocScopeLevel: "system",
		},
		{
			ProjectID:     1102,
			Name:          "archdoc-product",
			Namespace:     "sandbox",
			DefaultLang:   "Markdown",
			SubsystemKey:  "",
			Description:   "产品级架构文档仓（绑定 CODE_SANDBOX，供 SBX_TRADE/SBX_RISK 向上继承）",
			IsDocRepo:     true,
			DocScopeLevel: "product",
		},
		{
			ProjectID:     1103,
			Name:          "archdoc-subsystem-motion",
			Namespace:     "sandbox",
			DefaultLang:   "Markdown",
			SubsystemKey:  "SBX_MOTION",
			Description:   "运动控制子系统架构文档仓（绑定 SBX_MOTION）",
			IsDocRepo:     true,
			DocScopeLevel: "subsystem",
		},
	}
}

// ReadRepoFiles 读取指定靶场仓的全部相对文件路径与字节内容。
func ReadRepoFiles(repoName string) (map[string][]byte, error) {
	out := make(map[string][]byte)
	err := fs.WalkDir(Files, repoName, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		data, err := Files.ReadFile(p)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(path.Clean(p), repoName+"/")
		if rel == "go.mod.tmpl" {
			rel = "go.mod"
		}
		out[rel] = data
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
