package seeder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"code-common/backend/depttree"
	"code-sandbox/corpus"

	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	LegacySandboxDeptCode = "SANDBOX_DEMO_DEPT"
	LegacySandboxDeptName = "沙箱仿真研发部"
	LegacyGatewayRepoName = "demo-go-trade-gateway"

	SandboxRootDeptCode = "SBX_ORG"
	SandboxBotUsername  = "sandbox-bot"
	SandboxBotEmail     = "sandbox-bot@sandbox.local"
	SandboxProductID    = "CODE_SANDBOX"
	SandboxSourceType   = "sandbox"
)

// UpOptions 描述沙箱播种参数。
type UpOptions struct {
	GitBaseURL   string
	CommitHashes map[string]string // 可选：repoName -> main HEAD 40 位 SHA
}

// Summary 描述播种结果。
type Summary struct {
	DepartmentsUpserted     int  `json:"departments_upserted"`
	UsersUpserted           int  `json:"users_upserted"`
	ProductID               uint `json:"product_id"`
	SubsystemsUpserted      int  `json:"subsystems_upserted"`
	GroupsUpserted          int  `json:"groups_upserted"`
	ModulesUpserted         int  `json:"modules_upserted"`
	RepositoriesUpserted    int  `json:"repositories_upserted"`
	DocRepoBindingsUpserted int  `json:"doc_repo_bindings_upserted"`
}

// CleanSummary 描述隔离清理结果。
type CleanSummary struct {
	RepositoriesDeleted    int64 `json:"repositories_deleted"`
	ArchElementsDeleted    int64 `json:"arch_elements_deleted"`
	DocRepoBindingsDeleted int64 `json:"doc_repo_bindings_deleted"`
	UsersDeleted           int64 `json:"users_deleted"`
	DepartmentsDeleted     int64 `json:"departments_deleted"`
}

// StatusSummary 描述当前数据库中沙箱记录统计。
type StatusSummary struct {
	DepartmentCount     int64    `json:"department_count"`
	UserCount           int64    `json:"user_count"`
	RepositoryCount     int64    `json:"repository_count"`
	ArchElementCount    int64    `json:"arch_element_count"`
	DocRepoBindingCount int64    `json:"doc_repo_binding_count"`
	Repositories        []string `json:"repositories"`
}

type deptSpec struct {
	Code       string
	Name       string
	ParentCode string
	Level      int
	LeaderEmp  string
}

type userSpec struct {
	Username   string
	Name       string
	EmployeeID string
	UniqueID   string
	DeptCode   string
	RolesJSON  string
}

type repoBindingSpec struct {
	Name          string
	DeptCode      string
	OwnerUsername string
	SubsystemID   string
	MemberNames   []string
}

type groupSpec struct {
	Identifier    string
	NameCn        string
	NameEn        string
	SubsystemID   string
	OwnerUsername string
	Description   string
}

type moduleSpec struct {
	Identifier    string
	NameCn        string
	NameEn        string
	GroupID       string
	RepoName      string
	Subdirectory  string
	FDCode        string
	Artifacts     string
	OwnerUsername string
	DevUsernames  []string
	Description   string
}

func deptSpecs() []deptSpec {
	return []deptSpec{
		{Code: "SBX_ORG", Name: "仿真研发中心", ParentCode: "", Level: 0, LeaderEmp: "SBX1001"},
		{Code: "SBX_DEPT_EQUIP", Name: "精密装备软件部", ParentCode: "SBX_ORG", Level: 1, LeaderEmp: "SBX1002"},
		{Code: "SBX_TEAM_MOTION", Name: "运动控制研发组", ParentCode: "SBX_DEPT_EQUIP", Level: 2, LeaderEmp: "SBX1003"},
		{Code: "SBX_DEPT_TRADE", Name: "核心交易平台部", ParentCode: "SBX_ORG", Level: 1, LeaderEmp: "SBX1004"},
		{Code: "SBX_TEAM_GW", Name: "交易网关研发组", ParentCode: "SBX_DEPT_TRADE", Level: 2, LeaderEmp: "SBX1005"},
		{Code: "SBX_TEAM_BILLING", Name: "清结算研发组", ParentCode: "SBX_DEPT_TRADE", Level: 2, LeaderEmp: "SBX1006"},
		{Code: "SBX_TEAM_ACCOUNT", Name: "账户资产研发组", ParentCode: "SBX_DEPT_TRADE", Level: 2, LeaderEmp: "SBX1013"},
		{Code: "SBX_TEAM_INVENTORY", Name: "库存履约研发组", ParentCode: "SBX_DEPT_TRADE", Level: 2, LeaderEmp: "SBX1014"},
		{Code: "SBX_TEAM_PAYMENT", Name: "支付渠道研发组", ParentCode: "SBX_DEPT_TRADE", Level: 2, LeaderEmp: "SBX1015"},
		{Code: "SBX_DEPT_RISK", Name: "智能风控研发部", ParentCode: "SBX_ORG", Level: 1, LeaderEmp: "SBX1007"},
		{Code: "SBX_TEAM_RISK", Name: "风控引擎研发组", ParentCode: "SBX_DEPT_RISK", Level: 2, LeaderEmp: "SBX1008"},
	}
}

func userSpecs() []userSpec {
	return []userSpec{
		{Username: "sandbox-bot", Name: "沙箱机器人", EmployeeID: "SBX1000", UniqueID: "sbx-u-1000", DeptCode: "SBX_ORG", RolesJSON: `["user"]`},
		{Username: "zhangmingyuan", Name: "张明远", EmployeeID: "SBX1001", UniqueID: "sbx-u-1001", DeptCode: "SBX_ORG", RolesJSON: `["user"]`},
		{Username: "linzhiyuan", Name: "林致远", EmployeeID: "SBX1002", UniqueID: "sbx-u-1002", DeptCode: "SBX_DEPT_EQUIP", RolesJSON: `["user"]`},
		{Username: "chenxinghe", Name: "陈星河", EmployeeID: "SBX1003", UniqueID: "sbx-u-1003", DeptCode: "SBX_TEAM_MOTION", RolesJSON: `["user"]`},
		{Username: "zhoujiahe", Name: "周嘉禾", EmployeeID: "SBX1004", UniqueID: "sbx-u-1004", DeptCode: "SBX_DEPT_TRADE", RolesJSON: `["user"]`},
		{Username: "suqinglan", Name: "苏清澜", EmployeeID: "SBX1005", UniqueID: "sbx-u-1005", DeptCode: "SBX_TEAM_GW", RolesJSON: `["user"]`},
		{Username: "lujingxing", Name: "陆景行", EmployeeID: "SBX1006", UniqueID: "sbx-u-1006", DeptCode: "SBX_TEAM_BILLING", RolesJSON: `["user"]`},
		{Username: "xuzhiwei", Name: "许知微", EmployeeID: "SBX1007", UniqueID: "sbx-u-1007", DeptCode: "SBX_DEPT_RISK", RolesJSON: `["user"]`},
		{Username: "shenmobai", Name: "沈墨白", EmployeeID: "SBX1008", UniqueID: "sbx-u-1008", DeptCode: "SBX_TEAM_RISK", RolesJSON: `["user"]`},
		{Username: "wangsiyuan", Name: "王思源", EmployeeID: "SBX1009", UniqueID: "sbx-u-1009", DeptCode: "SBX_TEAM_MOTION", RolesJSON: `["user"]`},
		{Username: "zhaozimo", Name: "赵子墨", EmployeeID: "SBX1010", UniqueID: "sbx-u-1010", DeptCode: "SBX_TEAM_GW", RolesJSON: `["user"]`},
		{Username: "sunruoxi", Name: "孙若曦", EmployeeID: "SBX1011", UniqueID: "sbx-u-1011", DeptCode: "SBX_TEAM_BILLING", RolesJSON: `["user"]`},
		{Username: "wumingzhe", Name: "吴明哲", EmployeeID: "SBX1012", UniqueID: "sbx-u-1012", DeptCode: "SBX_TEAM_RISK", RolesJSON: `["user"]`},
		{Username: "guchangan", Name: "顾长安", EmployeeID: "SBX1013", UniqueID: "sbx-u-1013", DeptCode: "SBX_TEAM_ACCOUNT", RolesJSON: `["user"]`},
		{Username: "xieyunshu", Name: "谢云舒", EmployeeID: "SBX1014", UniqueID: "sbx-u-1014", DeptCode: "SBX_TEAM_INVENTORY", RolesJSON: `["user"]`},
		{Username: "songqinghuan", Name: "宋清欢", EmployeeID: "SBX1015", UniqueID: "sbx-u-1015", DeptCode: "SBX_TEAM_PAYMENT", RolesJSON: `["user"]`},
		{Username: "hemingze", Name: "何明泽", EmployeeID: "SBX1016", UniqueID: "sbx-u-1016", DeptCode: "SBX_TEAM_ACCOUNT", RolesJSON: `["user"]`},
		{Username: "linqingya", Name: "林清雅", EmployeeID: "SBX1017", UniqueID: "sbx-u-1017", DeptCode: "SBX_TEAM_INVENTORY", RolesJSON: `["user"]`},
		{Username: "gaoyuchen", Name: "高宇晨", EmployeeID: "SBX1018", UniqueID: "sbx-u-1018", DeptCode: "SBX_TEAM_PAYMENT", RolesJSON: `["user"]`},
	}
}

func repoBindings() map[string]repoBindingSpec {
	return map[string]repoBindingSpec{
		"demo-cpp-motion-ctrl": {
			Name:          "demo-cpp-motion-ctrl",
			DeptCode:      "SBX_TEAM_MOTION",
			OwnerUsername: "chenxinghe",
			SubsystemID:   "SBX_MOTION",
			MemberNames:   []string{"chenxinghe", "wangsiyuan", "linzhiyuan"},
		},
		"demo-trade-order-gateway": {
			Name:          "demo-trade-order-gateway",
			DeptCode:      "SBX_TEAM_GW",
			OwnerUsername: "suqinglan",
			SubsystemID:   "SBX_TRADE",
			MemberNames:   []string{"suqinglan", "zhaozimo", "zhoujiahe"},
		},
		"demo-trade-cli": {
			Name:          "demo-trade-cli",
			DeptCode:      "SBX_TEAM_GW",
			OwnerUsername: "zhaozimo",
			SubsystemID:   "SBX_TRADE",
			MemberNames:   []string{"zhaozimo", "suqinglan"},
		},
		"demo-trade-account-svc": {
			Name:          "demo-trade-account-svc",
			DeptCode:      "SBX_TEAM_ACCOUNT",
			OwnerUsername: "guchangan",
			SubsystemID:   "SBX_TRADE",
			MemberNames:   []string{"guchangan", "hemingze", "zhoujiahe"},
		},
		"demo-trade-inventory-svc": {
			Name:          "demo-trade-inventory-svc",
			DeptCode:      "SBX_TEAM_INVENTORY",
			OwnerUsername: "xieyunshu",
			SubsystemID:   "SBX_TRADE",
			MemberNames:   []string{"xieyunshu", "linqingya", "zhoujiahe"},
		},
		"demo-trade-payment-alipay": {
			Name:          "demo-trade-payment-alipay",
			DeptCode:      "SBX_TEAM_PAYMENT",
			OwnerUsername: "songqinghuan",
			SubsystemID:   "SBX_TRADE",
			MemberNames:   []string{"songqinghuan", "gaoyuchen", "zhoujiahe"},
		},
		"demo-trade-payment-wechat": {
			Name:          "demo-trade-payment-wechat",
			DeptCode:      "SBX_TEAM_PAYMENT",
			OwnerUsername: "gaoyuchen",
			SubsystemID:   "SBX_TRADE",
			MemberNames:   []string{"gaoyuchen", "songqinghuan", "zhoujiahe"},
		},
		"demo-java-billing-svc": {
			Name:          "demo-java-billing-svc",
			DeptCode:      "SBX_TEAM_BILLING",
			OwnerUsername: "lujingxing",
			SubsystemID:   "SBX_TRADE",
			MemberNames:   []string{"lujingxing", "sunruoxi", "zhoujiahe"},
		},
		"demo-py-risk-api": {
			Name:          "demo-py-risk-api",
			DeptCode:      "SBX_TEAM_RISK",
			OwnerUsername: "shenmobai",
			SubsystemID:   "SBX_RISK",
			MemberNames:   []string{"shenmobai", "wumingzhe", "xuzhiwei"},
		},
		"archdoc-system": {
			Name:          "archdoc-system",
			DeptCode:      "SBX_ORG",
			OwnerUsername: "zhangmingyuan",
			SubsystemID:   "",
			MemberNames:   []string{"zhangmingyuan", "linzhiyuan", "zhoujiahe", "xuzhiwei"},
		},
		"archdoc-product": {
			Name:          "archdoc-product",
			DeptCode:      "SBX_ORG",
			OwnerUsername: "zhangmingyuan",
			SubsystemID:   "",
			MemberNames:   []string{"zhangmingyuan", "zhoujiahe", "xuzhiwei"},
		},
		"archdoc-subsystem-motion": {
			Name:          "archdoc-subsystem-motion",
			DeptCode:      "SBX_DEPT_EQUIP",
			OwnerUsername: "linzhiyuan",
			SubsystemID:   "SBX_MOTION",
			MemberNames:   []string{"linzhiyuan", "chenxinghe", "wangsiyuan"},
		},
	}
}

func groupSpecs() []groupSpec {
	return []groupSpec{
		{Identifier: "SBX_FG_MOTION_CORE", NameCn: "核心控制功能组", NameEn: "Motion Core Group", SubsystemID: "SBX_MOTION", OwnerUsername: "chenxinghe", Description: "伺服轴控制与传感器标定功能组"},
		{Identifier: "SBX_FG_MOTION_PROTO", NameCn: "通信配置功能组", NameEn: "Motion Protocol Group", SubsystemID: "SBX_MOTION", OwnerUsername: "chenxinghe", Description: "协议编解码与运行配置功能组"},
		{Identifier: "SBX_FG_TRADE_GW", NameCn: "交易网关功能组", NameEn: "Trade Gateway Group", SubsystemID: "SBX_TRADE", OwnerUsername: "suqinglan", Description: "交易终端与订单编排网关功能组"},
		{Identifier: "SBX_FG_ACCOUNT", NameCn: "账户资产功能组", NameEn: "Account Group", SubsystemID: "SBX_TRADE", OwnerUsername: "guchangan", Description: "资金账本扣款退款与对账摘要功能组"},
		{Identifier: "SBX_FG_INVENTORY", NameCn: "库存履约功能组", NameEn: "Inventory Group", SubsystemID: "SBX_TRADE", OwnerUsername: "xieyunshu", Description: "商品目录行情与库存预占回收功能组"},
		{Identifier: "SBX_FG_PAYMENT", NameCn: "支付渠道功能组", NameEn: "Payment Group", SubsystemID: "SBX_TRADE", OwnerUsername: "songqinghuan", Description: "支付宝与微信双渠道支付服务功能组"},
		{Identifier: "SBX_FG_BILLING", NameCn: "清结算对账功能组", NameEn: "Billing Group", SubsystemID: "SBX_TRADE", OwnerUsername: "lujingxing", Description: "清结算入账与批次对账功能组"},
		{Identifier: "SBX_FG_RISK_ENGINE", NameCn: "风控评分功能组", NameEn: "Risk Engine Group", SubsystemID: "SBX_RISK", OwnerUsername: "shenmobai", Description: "风控规则、特征评分与审计存储功能组"},
	}
}

func moduleSpecs() []moduleSpec {
	return []moduleSpec{
		// demo-cpp-motion-ctrl (4)
		{Identifier: "SBX_FM_MOTION", NameCn: "运动轴控制", NameEn: "motion", GroupID: "SBX_FG_MOTION_CORE", RepoName: "demo-cpp-motion-ctrl", Subdirectory: "motion", FDCode: "FD0101", Artifacts: "libmotion_axis.so:LCH,MCH", OwnerUsername: "chenxinghe", DevUsernames: []string{"chenxinghe", "wangsiyuan"}, Description: "轴状态机、轨迹规划与遥测上报"},
		{Identifier: "SBX_FM_SENSOR", NameCn: "传感器标定", NameEn: "sensor", GroupID: "SBX_FG_MOTION_CORE", RepoName: "demo-cpp-motion-ctrl", Subdirectory: "sensor", FDCode: "FD0102", Artifacts: "libsensor_calib.so:LCH", OwnerUsername: "wangsiyuan", DevUsernames: []string{"wangsiyuan", "chenxinghe"}, Description: "激光零偏标定与帧缓冲解析"},
		{Identifier: "SBX_FM_PROTOCOL", NameCn: "协议编解码", NameEn: "protocol", GroupID: "SBX_FG_MOTION_PROTO", RepoName: "demo-cpp-motion-ctrl", Subdirectory: "protocol", FDCode: "FD0103", Artifacts: "libmotion_proto.so:SCH,LCH", OwnerUsername: "chenxinghe", DevUsernames: []string{"chenxinghe", "wangsiyuan"}, Description: "JSON/Protobuf 编解码与指令分发"},
		{Identifier: "SBX_FM_CONFIG", NameCn: "配置管理", NameEn: "config", GroupID: "SBX_FG_MOTION_PROTO", RepoName: "demo-cpp-motion-ctrl", Subdirectory: "config", FDCode: "FD0104", Artifacts: "motion-ctrl-srv:LCH", OwnerUsername: "wangsiyuan", DevUsernames: []string{"wangsiyuan"}, Description: "运行参数加载与合法性校验"},
		// demo-trade-order-gateway (3) + demo-trade-cli (1)
		{Identifier: "SBX_FM_ORDER", NameCn: "订单编排", NameEn: "order", GroupID: "SBX_FG_TRADE_GW", RepoName: "demo-trade-order-gateway", Subdirectory: "order", FDCode: "FD0201", Artifacts: "order-gateway:SCH", OwnerUsername: "suqinglan", DevUsernames: []string{"suqinglan", "zhaozimo"}, Description: "订单主流程编排、缓存与摘要签名"},
		{Identifier: "SBX_FM_GW_CLIENTS", NameCn: "下游调用适配器", NameEn: "clients", GroupID: "SBX_FG_TRADE_GW", RepoName: "demo-trade-order-gateway", Subdirectory: "clients", FDCode: "FD0202", Artifacts: "order-gateway:SCH", OwnerUsername: "zhaozimo", DevUsernames: []string{"zhaozimo", "suqinglan"}, Description: "账户/库存/支付/风控下游客户端"},
		{Identifier: "SBX_FM_GW_API", NameCn: "网关接口层", NameEn: "gw-api", GroupID: "SBX_FG_TRADE_GW", RepoName: "demo-trade-order-gateway", Subdirectory: "api", FDCode: "FD0203", Artifacts: "order-gateway:SCH", OwnerUsername: "suqinglan", DevUsernames: []string{"suqinglan"}, Description: "订单网关 HTTP 接口与 DTO"},
		{Identifier: "SBX_FM_TRADE_CLI", NameCn: "交易终端命令行", NameEn: "trade-cli", GroupID: "SBX_FG_TRADE_GW", RepoName: "demo-trade-cli", Subdirectory: "commands", FDCode: "FD0204", Artifacts: "trade-cli:SCH", OwnerUsername: "zhaozimo", DevUsernames: []string{"zhaozimo"}, Description: "下单/查询/批量压测终端命令"},
		// demo-trade-account-svc (2)
		{Identifier: "SBX_FM_ACC_LEDGER", NameCn: "资金账本", NameEn: "ledger", GroupID: "SBX_FG_ACCOUNT", RepoName: "demo-trade-account-svc", Subdirectory: "ledger", FDCode: "FD0211", Artifacts: "account-svc:SCH", OwnerUsername: "guchangan", DevUsernames: []string{"guchangan", "hemingze"}, Description: "用户资金扣款与退款账本"},
		{Identifier: "SBX_FM_ACC_AUDIT", NameCn: "账本审计摘要", NameEn: "audit", GroupID: "SBX_FG_ACCOUNT", RepoName: "demo-trade-account-svc", Subdirectory: "audit", FDCode: "FD0212", Artifacts: "account-svc:SCH", OwnerUsername: "hemingze", DevUsernames: []string{"hemingze", "guchangan"}, Description: "余额变动流水与对账摘要导出"},
		// demo-trade-inventory-svc (2)
		{Identifier: "SBX_FM_INV_STOCK", NameCn: "库存预占与回收", NameEn: "stock", GroupID: "SBX_FG_INVENTORY", RepoName: "demo-trade-inventory-svc", Subdirectory: "stock", FDCode: "FD0221", Artifacts: "inventory-svc:SCH", OwnerUsername: "xieyunshu", DevUsernames: []string{"xieyunshu", "linqingya"}, Description: "库存预占锁定、释放与过期回收"},
		{Identifier: "SBX_FM_INV_CATALOG", NameCn: "商品目录计价", NameEn: "catalog", GroupID: "SBX_FG_INVENTORY", RepoName: "demo-trade-inventory-svc", Subdirectory: "catalog", FDCode: "FD0222", Artifacts: "inventory-svc:SCH", OwnerUsername: "linqingya", DevUsernames: []string{"linqingya"}, Description: "SKU 元数据查询与计价逻辑"},
		// demo-trade-payment-alipay (2) + demo-trade-payment-wechat (2)
		{Identifier: "SBX_FM_PAY_ALI_CH", NameCn: "支付宝渠道实现", NameEn: "alipay-channel", GroupID: "SBX_FG_PAYMENT", RepoName: "demo-trade-payment-alipay", Subdirectory: "channel", FDCode: "FD0231", Artifacts: "payment-alipay:SCH", OwnerUsername: "songqinghuan", DevUsernames: []string{"songqinghuan", "gaoyuchen"}, Description: "支付宝扣款与签名校验"},
		{Identifier: "SBX_FM_PAY_ALI_STL", NameCn: "支付宝清结算上报", NameEn: "alipay-settlement", GroupID: "SBX_FG_PAYMENT", RepoName: "demo-trade-payment-alipay", Subdirectory: "settlement", FDCode: "FD0232", Artifacts: "payment-alipay:SCH", OwnerUsername: "songqinghuan", DevUsernames: []string{"songqinghuan"}, Description: "上报支付流水至清结算服务"},
		{Identifier: "SBX_FM_PAY_WX_CH", NameCn: "微信渠道实现", NameEn: "wechat-channel", GroupID: "SBX_FG_PAYMENT", RepoName: "demo-trade-payment-wechat", Subdirectory: "channel", FDCode: "FD0233", Artifacts: "payment-wechat:SCH", OwnerUsername: "gaoyuchen", DevUsernames: []string{"gaoyuchen", "songqinghuan"}, Description: "微信支付扣款与回调签名"},
		{Identifier: "SBX_FM_PAY_WX_STL", NameCn: "微信清结算上报", NameEn: "wechat-settlement", GroupID: "SBX_FG_PAYMENT", RepoName: "demo-trade-payment-wechat", Subdirectory: "settlement", FDCode: "FD0234", Artifacts: "payment-wechat:SCH", OwnerUsername: "gaoyuchen", DevUsernames: []string{"gaoyuchen"}, Description: "上报微信流水至清结算服务"},
		// demo-java-billing-svc (3)
		{Identifier: "SBX_FM_BILL_CTRL", NameCn: "账务接入层", NameEn: "controller", GroupID: "SBX_FG_BILLING", RepoName: "demo-java-billing-svc", Subdirectory: "src/main/java/com/sandbox/billing/controller", FDCode: "FD0241", Artifacts: "billing-svc.jar:SCH", OwnerUsername: "lujingxing", DevUsernames: []string{"lujingxing", "sunruoxi"}, Description: "清结算入账请求接入"},
		{Identifier: "SBX_FM_BILL_SVC", NameCn: "账务核心服务", NameEn: "service", GroupID: "SBX_FG_BILLING", RepoName: "demo-java-billing-svc", Subdirectory: "src/main/java/com/sandbox/billing/service", FDCode: "FD0242", Artifacts: "billing-svc.jar:SCH", OwnerUsername: "sunruoxi", DevUsernames: []string{"sunruoxi", "lujingxing"}, Description: "入账校验与记账服务"},
		{Identifier: "SBX_FM_BILL_RECON", NameCn: "批次对账", NameEn: "reconcile", GroupID: "SBX_FG_BILLING", RepoName: "demo-java-billing-svc", Subdirectory: "src/main/java/com/sandbox/billing/reconcile", FDCode: "FD0243", Artifacts: "billing-svc.jar:SCH", OwnerUsername: "lujingxing", DevUsernames: []string{"lujingxing", "sunruoxi"}, Description: "渠道日终对账摘要生成"},
		// demo-py-risk-api (4)
		{Identifier: "SBX_FM_RULES", NameCn: "风控规则", NameEn: "rules", GroupID: "SBX_FG_RISK_ENGINE", RepoName: "demo-py-risk-api", Subdirectory: "rules", FDCode: "FD0301", Artifacts: "risk-api-pkg:SCH", OwnerUsername: "shenmobai", DevUsernames: []string{"shenmobai", "wumingzhe"}, Description: "黑名单与阈值比对规则"},
		{Identifier: "SBX_FM_SCORING", NameCn: "风险评分", NameEn: "scoring", GroupID: "SBX_FG_RISK_ENGINE", RepoName: "demo-py-risk-api", Subdirectory: "scoring", FDCode: "FD0302", Artifacts: "risk-api-pkg:SCH", OwnerUsername: "wumingzhe", DevUsernames: []string{"wumingzhe", "shenmobai"}, Description: "交易特征提取与实时评分"},
		{Identifier: "SBX_FM_STORAGE", NameCn: "审计存储", NameEn: "storage", GroupID: "SBX_FG_RISK_ENGINE", RepoName: "demo-py-risk-api", Subdirectory: "storage", FDCode: "FD0303", Artifacts: "risk-api-pkg:SCH", OwnerUsername: "wumingzhe", DevUsernames: []string{"wumingzhe"}, Description: "风控告警查询与审计写入"},
		{Identifier: "SBX_FM_RISK_API", NameCn: "风控接口", NameEn: "api", GroupID: "SBX_FG_RISK_ENGINE", RepoName: "demo-py-risk-api", Subdirectory: "api", FDCode: "FD0304", Artifacts: "risk-api-pkg:SCH", OwnerUsername: "shenmobai", DevUsernames: []string{"shenmobai", "wumingzhe"}, Description: "风控评估 HTTP 契约与处理器"},
		// demo-trade-cli client (1)
		{Identifier: "SBX_FM_CLI_CLIENT", NameCn: "网关调用客户端", NameEn: "cli-client", GroupID: "SBX_FG_TRADE_GW", RepoName: "demo-trade-cli", Subdirectory: "client", FDCode: "FD0205", Artifacts: "trade-cli:SCH", OwnerUsername: "zhaozimo", DevUsernames: []string{"zhaozimo"}, Description: "调用 order-gateway 的 HTTP 客户端与退避"},
	}
}

// Up 幂等播种沙箱三级部门树、多角色研发人员、四级架构树及 4 个靶场仓记录。
func Up(ctx context.Context, db *gorm.DB, gitBaseURL string) (*Summary, error) {
	return UpWithOptions(ctx, db, UpOptions{GitBaseURL: gitBaseURL})
}

// UpWithOptions 幂等播种完整 CodeBench 沙箱演示数据，并可选写入各仓真实 HEAD Commit Hash。
func UpWithOptions(ctx context.Context, db *gorm.DB, opts UpOptions) (*Summary, error) {
	if db == nil {
		return nil, errors.New("db 不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	baseURL := strings.TrimRight(strings.TrimSpace(opts.GitBaseURL), "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:9085"
	}

	sum := &Summary{}
	var err error
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 构建三级部门树（回写规范 id_path / dept_path）
		deptsByCode := make(map[string]*Department)
		for _, spec := range deptSpecs() {
			var parent *Department
			if spec.ParentCode != "" {
				parent = deptsByCode[spec.ParentCode]
			}
			dept, dErr := ensureDepartment(tx, spec, parent)
			if dErr != nil {
				return dErr
			}
			deptsByCode[spec.Code] = dept
			sum.DepartmentsUpserted++
		}

		// 2. 构建多角色研发人员并绑定所属部门路径
		usersByName := make(map[string]*User)
		usersByEmp := make(map[string]*User)
		for _, spec := range userSpecs() {
			dept := deptsByCode[spec.DeptCode]
			if dept == nil {
				return fmt.Errorf("未找到用户 %s 所属部门 %s", spec.Username, spec.DeptCode)
			}
			u, uErr := ensureUser(tx, spec, dept)
			if uErr != nil {
				return uErr
			}
			usersByName[spec.Username] = u
			usersByEmp[spec.EmployeeID] = u
			sum.UsersUpserted++
		}

		// 3. 回写各级部门负责人（LeaderID / ManagerEmpNo）
		for _, spec := range deptSpecs() {
			dept := deptsByCode[spec.Code]
			leader := usersByEmp[spec.LeaderEmp]
			if dept == nil || leader == nil {
				continue
			}
			if uErr := tx.Model(&Department{}).Where("id = ?", dept.ID).Updates(map[string]any{
				"leader_id":      leader.ID,
				"manager_emp_no": leader.EmployeeID,
			}).Error; uErr != nil {
				return fmt.Errorf("更新部门 %s 负责人失败: %w", spec.Code, uErr)
			}
		}

		productOwner := usersByName["zhangmingyuan"]
		if productOwner == nil {
			return errors.New("缺少沙箱产品负责人 zhangmingyuan")
		}

		// 4. 播种 Product 与 3 个 Subsystem
		product, pErr := ensureArchElement(tx, ArchitectureElement{
			Identifier:  SandboxProductID,
			NameCn:      "现网仿真靶场",
			NameEn:      "Code Sandbox",
			Type:        "product",
			OwnerID:     &productOwner.ID,
			Description: "用于封闭网络离线联调与演示的数字孪生产品树",
			CreatedBy:   &productOwner.ID,
			UpdatedBy:   &productOwner.ID,
		})
		if pErr != nil {
			return pErr
		}
		sum.ProductID = product.ID

		subDefs := []struct {
			ID            string
			Name          string
			En            string
			OwnerUsername string
			Desc          string
		}{
			{ID: "SBX_MOTION", Name: "运动控制子系统", En: "Motion Control", OwnerUsername: "linzhiyuan", Desc: "精密多轴运动控制与传感器采集子系统"},
			{ID: "SBX_TRADE", Name: "交易结算子系统", En: "Trade & Billing", OwnerUsername: "zhoujiahe", Desc: "交易聚合网关与清结算对账子系统"},
			{ID: "SBX_RISK", Name: "风控评估子系统", En: "Risk Engine", OwnerUsername: "xuzhiwei", Desc: "实时风控规则引擎与评分审计子系统"},
		}
		subByID := make(map[string]*ArchitectureElement, len(subDefs))
		for _, sd := range subDefs {
			owner := usersByName[sd.OwnerUsername]
			el, sErr := ensureArchElement(tx, ArchitectureElement{
				Identifier:  sd.ID,
				NameCn:      sd.Name,
				NameEn:      sd.En,
				Type:        "subsystem",
				ParentID:    &product.ID,
				OwnerID:     &owner.ID,
				Description: sd.Desc,
				CreatedBy:   &productOwner.ID,
				UpdatedBy:   &productOwner.ID,
			})
			if sErr != nil {
				return sErr
			}
			subByID[sd.ID] = el
			sum.SubsystemsUpserted++
		}

		// 5. 播种 5 个功能组（Group）
		groupByID := make(map[string]*ArchitectureElement, len(groupSpecs()))
		for _, gs := range groupSpecs() {
			sub := subByID[gs.SubsystemID]
			owner := usersByName[gs.OwnerUsername]
			el, gErr := ensureArchElement(tx, ArchitectureElement{
				Identifier:  gs.Identifier,
				NameCn:      gs.NameCn,
				NameEn:      gs.NameEn,
				Type:        "group",
				ParentID:    &sub.ID,
				OwnerID:     &owner.ID,
				Description: gs.Description,
				CreatedBy:   &productOwner.ID,
				UpdatedBy:   &productOwner.ID,
			})
			if gErr != nil {
				return gErr
			}
			groupByID[gs.Identifier] = el
			sum.GroupsUpserted++
		}

		// 6. 播种 4 个代码仓（绑定三级部门、负责人、子系统、相关成员、HEAD Hash）
		bindings := repoBindings()
		repoByName := make(map[string]*Repository)
		for _, spec := range corpus.Repos() {
			bind, ok := bindings[spec.Name]
			if !ok {
				return fmt.Errorf("未配置仓库 %s 的沙箱组织绑定", spec.Name)
			}
			dept := deptsByCode[bind.DeptCode]
			owner := usersByName[bind.OwnerUsername]
			var subIDPtr *uint
			if bind.SubsystemID != "" {
				if subEl := subByID[bind.SubsystemID]; subEl != nil {
					sid := subEl.ID
					subIDPtr = &sid
				}
			}
			memberIDs := make([]uint, 0, len(bind.MemberNames))
			for _, mn := range bind.MemberNames {
				if mu := usersByName[mn]; mu != nil {
					memberIDs = append(memberIDs, mu.ID)
				}
			}
			memberRaw, mErr := json.Marshal(memberIDs)
			if mErr != nil {
				return fmt.Errorf("序列化仓库 %s related_members 失败: %w", spec.Name, mErr)
			}
			repoURL := fmt.Sprintf("%s/%s/%s.git", baseURL, spec.Namespace, spec.Name)
			commitHash := strings.TrimSpace(opts.CommitHashes[spec.Name])
			repo, rErr := upsertRepo(tx, Repository{
				DepartmentID:     &dept.ID,
				Name:             spec.Name,
				ProjectID:        strconv.FormatInt(spec.ProjectID, 10),
				URL:              repoURL,
				HTTPURL:          repoURL,
				OwnerID:          owner.ID,
				Branch:           "main",
				SubsystemID:      subIDPtr,
				ServiceGroup:     bind.SubsystemID,
				RelatedMembers:   datatypes.JSON(memberRaw),
				IsActive:         true,
				LastCommitHash:   commitHash,
				SourceType:       SandboxSourceType,
				ManagedGroupPath: spec.Namespace,
			})
			if rErr != nil {
				return rErr
			}
			repoByName[spec.Name] = repo
			sum.RepositoriesUpserted++
		}

		// 7. 播种 15 个功能模块（Module，绑定 FDCode / Artifacts / RepoID / Subdirectory / RelatedDevelopers）
		validModIDs := make(map[string]bool, len(moduleSpecs()))
		for _, ms := range moduleSpecs() {
			grp := groupByID[ms.GroupID]
			repo := repoByName[ms.RepoName]
			owner := usersByName[ms.OwnerUsername]
			devKeys := make([]string, 0, len(ms.DevUsernames))
			for _, dn := range ms.DevUsernames {
				if du := usersByName[dn]; du != nil {
					devKeys = append(devKeys, strconv.FormatUint(uint64(du.ID), 10))
				}
			}
			devRaw, dErr := json.Marshal(devKeys)
			if dErr != nil {
				return fmt.Errorf("序列化模块 %s related_developers 失败: %w", ms.Identifier, dErr)
			}
			_, mErr := ensureArchElement(tx, ArchitectureElement{
				Identifier:        ms.Identifier,
				NameCn:            ms.NameCn,
				NameEn:            ms.NameEn,
				Type:              "module",
				ParentID:          &grp.ID,
				OwnerID:           &owner.ID,
				RepoID:            &repo.ID,
				Subdirectory:      ms.Subdirectory,
				FDCode:            ms.FDCode,
				Artifacts:         ms.Artifacts,
				RelatedDevelopers: datatypes.JSON(devRaw),
				Description:       ms.Description,
				CreatedBy:         &productOwner.ID,
				UpdatedBy:         &productOwner.ID,
			})
			if mErr != nil {
				return mErr
			}
			validModIDs[ms.Identifier] = true
			sum.ModulesUpserted++
		}

		// 8. 若共享库存在 archdoc_scope_doc_repos 表，幂等绑定 3 层联邦文档仓（SBX_TRADE/SBX_RISK 留白演示向上继承）
		if tx.Migrator().HasTable((ScopeDocRepoBinding{}).TableName()) {
			bindingsToSeed := []struct {
				ScopeKey   string
				ScopeLevel string
				ArchID     *uint
				RepoName   string
			}{
				{ScopeKey: "system", ScopeLevel: "system", ArchID: nil, RepoName: "archdoc-system"},
				{ScopeKey: fmt.Sprintf("arch:%d", product.ID), ScopeLevel: "product", ArchID: &product.ID, RepoName: "archdoc-product"},
			}
			if subMotion := subByID["SBX_MOTION"]; subMotion != nil {
				sid := subMotion.ID
				bindingsToSeed = append(bindingsToSeed, struct {
					ScopeKey   string
					ScopeLevel string
					ArchID     *uint
					RepoName   string
				}{ScopeKey: fmt.Sprintf("arch:%d", sid), ScopeLevel: "subsystem", ArchID: &sid, RepoName: "archdoc-subsystem-motion"})
			}
			for _, bs := range bindingsToSeed {
				docRepo := repoByName[bs.RepoName]
				if docRepo == nil {
					continue
				}
				rec := ScopeDocRepoBinding{
					ScopeKey:       bs.ScopeKey,
					ScopeLevel:     bs.ScopeLevel,
					ArchElementID:  bs.ArchID,
					RepoID:         docRepo.ID,
					DocRootPath:    "",
					Branch:         "main",
					SyncMode:       "git_ssot",
					RepoRole:       "docs_only",
					AutoIndex:      true,
					LastSyncStatus: "never",
					UpdatedBy:      &productOwner.ID,
				}
				if bErr := tx.Clauses(clause.OnConflict{
					Columns: []clause.Column{{Name: "scope_key"}},
					DoUpdates: clause.AssignmentColumns([]string{
						"scope_level", "arch_element_id", "repo_id", "doc_root_path",
						"branch", "sync_mode", "repo_role", "auto_index", "updated_by",
					}),
				}).Create(&rec).Error; bErr != nil {
					return fmt.Errorf("绑定文档仓 %s (%s) 失败: %w", bs.RepoName, bs.ScopeKey, bErr)
				}
				sum.DocRepoBindingsUpserted++
			}
		}

		// 9. 平滑升级：清理旧版 3 层直挂模块与旧单层部门 SANDBOX_DEMO_DEPT
		if err := cleanupLegacySandboxRows(tx, subByID, validModIDs); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return sum, nil
}

// Down 严格按沙箱命名空间与 source_type 清理全部沙箱数据，绝不误删业务库数据。
func Down(ctx context.Context, db *gorm.DB) (*CleanSummary, error) {
	if db == nil {
		return nil, errors.New("db 不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	sum := &CleanSummary{}

	allowedNames := make([]string, 0, len(corpus.Repos())+1)
	for _, spec := range corpus.Repos() {
		allowedNames = append(allowedNames, spec.Name)
	}
	allowedNames = append(allowedNames, LegacyGatewayRepoName)

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 删除 CODE_SANDBOX 整棵架构树（BFS 按叶节点到根节点倒序删除）
		var product ArchitectureElement
		if pErr := tx.Where("identifier = ? AND type = ?", SandboxProductID, "product").First(&product).Error; pErr == nil {
			orderedIDs, bfsErr := collectSubtreeIDsPostOrder(tx, product.ID)
			if bfsErr != nil {
				return bfsErr
			}
			for _, id := range orderedIDs {
				res := tx.Delete(&ArchitectureElement{}, id)
				if res.Error != nil {
					return res.Error
				}
				sum.ArchElementsDeleted += res.RowsAffected
			}
		} else if !errors.Is(pErr, gorm.ErrRecordNotFound) {
			return pErr
		}

		// 2. 若存在 archdoc_scope_doc_repos，先清理仅指向沙箱文档仓的绑定记录
		if tx.Migrator().HasTable((ScopeDocRepoBinding{}).TableName()) {
			var docRepoIDs []uint
			if err := tx.Model(&Repository{}).
				Where("source_type = ? AND name IN ?", SandboxSourceType, []string{"archdoc-system", "archdoc-product", "archdoc-subsystem-motion"}).
				Pluck("id", &docRepoIDs).Error; err != nil {
				return err
			}
			if len(docRepoIDs) > 0 {
				resBind := tx.Where("repo_id IN ?", docRepoIDs).Delete(&ScopeDocRepoBinding{})
				if resBind.Error != nil {
					return resBind.Error
				}
				sum.DocRepoBindingsDeleted = resBind.RowsAffected
			}
		}

		// 3. 删除沙箱 repositories（双重约束：source_type='sandbox' 且名称在白名单内）
		resRepo := tx.Where("source_type = ? AND name IN ?", SandboxSourceType, allowedNames).Delete(&Repository{})
		if resRepo.Error != nil {
			return resRepo.Error
		}
		sum.RepositoriesDeleted = resRepo.RowsAffected

		// 3. 置空沙箱部门的 leader_id，解除删除沙箱用户时的外键引用
		if uErr := tx.Model(&Department{}).
			Where("dept_code LIKE ? OR dept_code = ?", "SBX_%", LegacySandboxDeptCode).
			Updates(map[string]any{"leader_id": nil, "manager_emp_no": ""}).Error; uErr != nil {
			return uErr
		}

		// 4. 删除未被任何非沙箱仓引用的 @sandbox.local 沙箱用户
		var sandboxUsers []User
		if err := tx.Where("email LIKE ?", "%@sandbox.local").Find(&sandboxUsers).Error; err != nil {
			return err
		}
		for _, u := range sandboxUsers {
			var remainRepos int64
			if cErr := tx.Model(&Repository{}).Where("owner_id = ?", u.ID).Count(&remainRepos).Error; cErr != nil {
				return cErr
			}
			if remainRepos > 0 {
				continue
			}
			resUser := tx.Delete(&User{}, u.ID)
			if resUser.Error != nil {
				return resUser.Error
			}
			sum.UsersDeleted += resUser.RowsAffected
		}

		// 5. 按 level DESC 从叶子到根删除无剩余引用的沙箱部门（兼容旧 SANDBOX_DEMO_DEPT）
		var sandboxDepts []Department
		if err := tx.Where("dept_code LIKE ? OR dept_code = ?", "SBX_%", LegacySandboxDeptCode).
			Order("level DESC, id DESC").
			Find(&sandboxDepts).Error; err != nil {
			return err
		}
		for _, d := range sandboxDepts {
			var remainUsers, remainRepos, remainChildren int64
			if cErr := tx.Model(&User{}).Where("department_id = ?", d.ID).Count(&remainUsers).Error; cErr != nil {
				return cErr
			}
			if cErr := tx.Model(&Repository{}).Where("department_id = ?", d.ID).Count(&remainRepos).Error; cErr != nil {
				return cErr
			}
			if cErr := tx.Model(&Department{}).Where("parent_id = ?", d.ID).Count(&remainChildren).Error; cErr != nil {
				return cErr
			}
			if remainUsers == 0 && remainRepos == 0 && remainChildren == 0 {
				resDept := tx.Delete(&Department{}, d.ID)
				if resDept.Error != nil {
					return resDept.Error
				}
				sum.DepartmentsDeleted += resDept.RowsAffected
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return sum, nil
}

// Status 查询当前数据库中沙箱靶场记录状态。
func Status(ctx context.Context, db *gorm.DB) (*StatusSummary, error) {
	if db == nil {
		return nil, errors.New("db 不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var repos []Repository
	if err := db.WithContext(ctx).Where("source_type = ?", SandboxSourceType).Order("name asc").Find(&repos).Error; err != nil {
		return nil, err
	}
	names := make([]string, 0, len(repos))
	for _, r := range repos {
		names = append(names, r.Name)
	}
	var archCount, deptCount, userCount, docBindCount int64
	if err := db.WithContext(ctx).Model(&ArchitectureElement{}).
		Where("identifier = ? OR identifier LIKE ?", SandboxProductID, "SBX_%").
		Count(&archCount).Error; err != nil {
		return nil, err
	}
	if err := db.WithContext(ctx).Model(&Department{}).
		Where("dept_code LIKE ? OR dept_code = ?", "SBX_%", LegacySandboxDeptCode).
		Count(&deptCount).Error; err != nil {
		return nil, err
	}
	if err := db.WithContext(ctx).Model(&User{}).
		Where("email LIKE ?", "%@sandbox.local").
		Count(&userCount).Error; err != nil {
		return nil, err
	}
	if db.WithContext(ctx).Migrator().HasTable((ScopeDocRepoBinding{}).TableName()) {
		var docRepoIDs []uint
		if err := db.WithContext(ctx).Model(&Repository{}).
			Where("source_type = ? AND name IN ?", SandboxSourceType, []string{"archdoc-system", "archdoc-product", "archdoc-subsystem-motion"}).
			Pluck("id", &docRepoIDs).Error; err != nil {
			return nil, err
		}
		if len(docRepoIDs) > 0 {
			if err := db.WithContext(ctx).Model(&ScopeDocRepoBinding{}).
				Where("repo_id IN ?", docRepoIDs).
				Count(&docBindCount).Error; err != nil {
				return nil, err
			}
		}
	}
	return &StatusSummary{
		DepartmentCount:     deptCount,
		UserCount:           userCount,
		RepositoryCount:     int64(len(repos)),
		ArchElementCount:    archCount,
		DocRepoBindingCount: docBindCount,
		Repositories:        names,
	}, nil
}

func collectSubtreeIDsPostOrder(tx *gorm.DB, rootID uint) ([]uint, error) {
	levels := [][]uint{{rootID}}
	frontier := []uint{rootID}
	for len(frontier) > 0 {
		var children []uint
		if err := tx.Model(&ArchitectureElement{}).Where("parent_id IN ?", frontier).Pluck("id", &children).Error; err != nil {
			return nil, err
		}
		if len(children) == 0 {
			break
		}
		levels = append(levels, children)
		frontier = children
	}
	var out []uint
	for i := len(levels) - 1; i >= 0; i-- {
		out = append(out, levels[i]...)
	}
	return out, nil
}

func cleanupLegacySandboxRows(tx *gorm.DB, subByID map[string]*ArchitectureElement, validModIDs map[string]bool) error {
	// 清理已拆分的旧版合并仓 demo-go-trade-gateway（仅限 source_type='sandbox'）
	if err := tx.Where("source_type = ? AND name = ?", SandboxSourceType, LegacyGatewayRepoName).Delete(&Repository{}).Error; err != nil {
		return err
	}
	// 清理已重构移除的旧版模块标识（如旧 SBX_FM_ACCOUNT/INVENTORY/PAYMENT）
	var allMods []ArchitectureElement
	if err := tx.Where("identifier LIKE ? AND type = ?", "SBX_FM_%", "module").Find(&allMods).Error; err != nil {
		return err
	}
	for _, m := range allMods {
		if !validModIDs[m.Identifier] {
			if delErr := tx.Delete(&ArchitectureElement{}, m.ID).Error; delErr != nil {
				return delErr
			}
		}
	}

	subIDs := make([]uint, 0, len(subByID))
	for _, s := range subByID {
		subIDs = append(subIDs, s.ID)
	}
	if len(subIDs) > 0 {
		var legacyMods []ArchitectureElement
		if err := tx.Where("parent_id IN ? AND type = ?", subIDs, "module").Find(&legacyMods).Error; err != nil {
			return err
		}
		for _, lm := range legacyMods {
			if !validModIDs[lm.Identifier] {
				if delErr := tx.Delete(&ArchitectureElement{}, lm.ID).Error; delErr != nil {
					return delErr
				}
			}
		}
	}

	var legacyDept Department
	if err := tx.Where("dept_code = ? AND name = ?", LegacySandboxDeptCode, LegacySandboxDeptName).First(&legacyDept).Error; err == nil {
		var remainUsers, remainRepos int64
		if cErr := tx.Model(&User{}).Where("department_id = ?", legacyDept.ID).Count(&remainUsers).Error; cErr != nil {
			return cErr
		}
		if cErr := tx.Model(&Repository{}).Where("department_id = ?", legacyDept.ID).Count(&remainRepos).Error; cErr != nil {
			return cErr
		}
		if remainUsers == 0 && remainRepos == 0 {
			if delErr := tx.Delete(&Department{}, legacyDept.ID).Error; delErr != nil {
				return delErr
			}
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

func ensureDepartment(tx *gorm.DB, spec deptSpec, parent *Department) (*Department, error) {
	var dept Department
	err := tx.Where("dept_code = ?", spec.Code).First(&dept).Error
	var parentID *uint
	parentIDPath := ""
	parentDeptPath := ""
	if parent != nil {
		pid := parent.ID
		parentID = &pid
		parentIDPath = parent.IDPath
		parentDeptPath = parent.DeptPath
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		dept = Department{
			Name:      spec.Name,
			DeptCode:  spec.Code,
			ParentID:  parentID,
			Level:     spec.Level,
			ExtSource: SandboxSourceType,
		}
		if cErr := tx.Create(&dept).Error; cErr != nil {
			return nil, fmt.Errorf("创建沙箱部门 %s 失败: %w", spec.Code, cErr)
		}
	} else if err != nil {
		return nil, err
	}

	idPath := depttree.BuildIDPath(parentIDPath, dept.ID)
	deptPath := depttree.BuildDeptPath(parentDeptPath, spec.Name)
	updates := map[string]any{
		"name":       spec.Name,
		"dept_code":  spec.Code,
		"parent_id":  parentID,
		"level":      spec.Level,
		"id_path":    idPath,
		"dept_path":  deptPath,
		"ext_source": SandboxSourceType,
	}
	if uErr := tx.Model(&dept).Updates(updates).Error; uErr != nil {
		return nil, fmt.Errorf("更新沙箱部门 %s 路径失败: %w", spec.Code, uErr)
	}
	dept.ParentID = parentID
	dept.Level = spec.Level
	dept.IDPath = idPath
	dept.DeptPath = deptPath
	return &dept, nil
}

func ensureUser(tx *gorm.DB, spec userSpec, dept *Department) (*User, error) {
	email := spec.Username + "@sandbox.local"
	var u User
	err := tx.Where("email = ?", email).First(&u).Error
	uidCopy := spec.UniqueID
	if errors.Is(err, gorm.ErrRecordNotFound) {
		u = User{
			UniqueID:     &uidCopy,
			EmployeeID:   spec.EmployeeID,
			EmployeeType: "FTE",
			Email:        email,
			Username:     spec.Username,
			Name:         spec.Name,
			Password:     "!disabled-sandbox-account!",
			RegMethod:    SandboxSourceType,
			IsActive:     true,
			Roles:        datatypes.JSON(spec.RolesJSON),
			DepartmentID: &dept.ID,
			IDPath:       dept.IDPath,
			DeptPath:     dept.DeptPath,
		}
		if cErr := tx.Create(&u).Error; cErr != nil {
			return nil, fmt.Errorf("创建沙箱用户 %s 失败: %w", spec.Username, cErr)
		}
		return &u, nil
	}
	if err != nil {
		return nil, err
	}
	updates := map[string]any{
		"unique_id":     spec.UniqueID,
		"employee_id":   spec.EmployeeID,
		"employee_type": "FTE",
		"username":      spec.Username,
		"name":          spec.Name,
		"reg_method":    SandboxSourceType,
		"is_active":     true,
		"roles":         datatypes.JSON(spec.RolesJSON),
		"department_id": dept.ID,
		"id_path":       dept.IDPath,
		"dept_path":     dept.DeptPath,
	}
	if uErr := tx.Model(&u).Updates(updates).Error; uErr != nil {
		return nil, fmt.Errorf("更新沙箱用户 %s 失败: %w", spec.Username, uErr)
	}
	u.EmployeeID = spec.EmployeeID
	u.DepartmentID = &dept.ID
	u.IDPath = dept.IDPath
	u.DeptPath = dept.DeptPath
	return &u, nil
}

func ensureArchElement(tx *gorm.DB, desired ArchitectureElement) (*ArchitectureElement, error) {
	var el ArchitectureElement
	err := tx.Where("identifier = ? AND type = ?", desired.Identifier, desired.Type).First(&el).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if cErr := tx.Create(&desired).Error; cErr != nil {
			return nil, fmt.Errorf("创建架构元素 %s 失败: %w", desired.Identifier, cErr)
		}
		return &desired, nil
	}
	if err != nil {
		return nil, err
	}
	updates := map[string]any{
		"name_cn":            desired.NameCn,
		"name_en":            desired.NameEn,
		"parent_id":          desired.ParentID,
		"owner_id":           desired.OwnerID,
		"repo_id":            desired.RepoID,
		"subdirectory":       desired.Subdirectory,
		"fd_code":            desired.FDCode,
		"artifacts":          desired.Artifacts,
		"related_developers": desired.RelatedDevelopers,
		"description":        desired.Description,
		"updated_by":         desired.UpdatedBy,
	}
	if uErr := tx.Model(&el).Updates(updates).Error; uErr != nil {
		return nil, fmt.Errorf("更新架构元素 %s 失败: %w", desired.Identifier, uErr)
	}
	return &el, nil
}

func upsertRepo(tx *gorm.DB, desired Repository) (*Repository, error) {
	var existing Repository
	err := tx.Where("name = ?", desired.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if cErr := tx.Create(&desired).Error; cErr != nil {
			return nil, fmt.Errorf("创建沙箱仓库 %s 失败: %w", desired.Name, cErr)
		}
		return &desired, nil
	}
	if err != nil {
		return nil, err
	}
	if existing.SourceType != SandboxSourceType {
		return nil, fmt.Errorf("仓库 %q 已存在且非沙箱记录 (source_type=%q)，拒绝覆盖", desired.Name, existing.SourceType)
	}
	updates := map[string]any{
		"department_id":      desired.DepartmentID,
		"project_id":         desired.ProjectID,
		"url":                desired.URL,
		"http_url":           desired.HTTPURL,
		"owner_id":           desired.OwnerID,
		"branch":             desired.Branch,
		"subsystem_id":       desired.SubsystemID,
		"service_group":      desired.ServiceGroup,
		"related_members":    desired.RelatedMembers,
		"is_active":          desired.IsActive,
		"source_type":        SandboxSourceType,
		"managed_group_path": desired.ManagedGroupPath,
	}
	if desired.LastCommitHash != "" {
		updates["last_commit_hash"] = desired.LastCommitHash
	}
	if uErr := tx.Model(&existing).Updates(updates).Error; uErr != nil {
		return nil, fmt.Errorf("更新沙箱仓库 %s 失败: %w", desired.Name, uErr)
	}
	return &existing, nil
}
