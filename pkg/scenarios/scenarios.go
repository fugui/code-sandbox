package scenarios

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"code-sandbox/corpus"
)

// ScenarioInfo 描述单个演进剧本的元数据。
type ScenarioInfo struct {
	Name        string `json:"name"`
	TargetRepo  string `json:"target_repo"`
	Description string `json:"description"`
}

// List 返回全部支持的 7 大动态演进剧本。
func List() []ScenarioInfo {
	return []ScenarioInfo{
		{
			Name:        "shield-slot-drift",
			TargetRepo:  "demo-cpp-motion-ctrl",
			Description: "在 protocol/json_codec.cpp 顶部插入 30 行无害注释/常量，验证词法定桩与槽位对账不重复建单",
		},
		{
			Name:        "shield-auto-close",
			TargetRepo:  "demo-cpp-motion-ctrl",
			Description: "修复 json_codec.cpp 中 cJSON_PrintUnformatted 泄漏并移除冗余源文件，验证缺陷台账自动关闭",
		},
		{
			Name:        "shield-mr-debate",
			TargetRepo:  "demo-cpp-motion-ctrl",
			Description: "新建 feat/mr-debate-check 分支并开 MR，引入 1 个真泄漏函数与 1 个 unique_ptr 安全函数",
		},
		{
			Name:        "archdoc-code-drift",
			TargetRepo:  "demo-cpp-motion-ctrl",
			Description: "新增 diagnostics/ 模块并更新 pg/motion_ctrl.proto 与 axis_controller.hpp，触发 code/module drift",
		},
		{
			Name:        "archdoc-writeback-check",
			TargetRepo:  "demo-cpp-motion-ctrl",
			Description: "模拟 archdoc/sync-demo 回写分支、提交架构文档并连续 2 次幂等 Upsert MR 验证复用同一 IID",
		},
		{
			Name:        "pipeline-noncomply",
			TargetRepo:  "demo-trade-order-gateway",
			Description: "新建修改 pg/order.proto 的 MR（保留陈旧测试分支），用于演练 code-pipeline MR 看护与合规整改",
		},
		{
			Name:        "contract-multi-impl-drift",
			TargetRepo:  "demo-trade-payment-wechat",
			Description: "在微信支付仓新建分支修改共享 pg/payment.proto 并提 MR（支付宝仓保持 v1），演练跨仓多实现契约分歧",
		},
		{
			Name:        "reset-repos",
			TargetRepo:  "all",
			Description: "通过本地 fakegit 或提示指引将靶场仓恢复到 sandbox-v1 基线",
		},
	}
}

// RunOptions 配置剧本执行参数。
type RunOptions struct {
	APIBaseURL string // 例如 http://127.0.0.1:9085/api/v4 或 http://127.0.0.1:9080/api/v4
	Token      string
	WebhookURL string // 可选：创建 MR 后主动触发 gitlab-proxy /_debug/trigger-mr-webhook
	HTTPClient *http.Client
}

// RunResult 返回剧本执行结果摘要。
type RunResult struct {
	Scenario string         `json:"scenario"`
	Repo     string         `json:"repo"`
	Details  map[string]any `json:"details"`
}

type apiClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

func newAPIClient(opts RunOptions) *apiClient {
	base := strings.TrimRight(strings.TrimSpace(opts.APIBaseURL), "/")
	if base == "" {
		base = "http://127.0.0.1:9085/api/v4"
	}
	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &apiClient{baseURL: base, token: strings.TrimSpace(opts.Token), httpClient: client}
}

func (c *apiClient) do(ctx context.Context, method, path string, payload any, okCodes ...int) ([]byte, int, error) {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, 0, err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, 0, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("PRIVATE-TOKEN", c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Printf("[scenarios] 关闭响应体失败: %v\n", closeErr)
		}
	}()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	for _, ok := range okCodes {
		if resp.StatusCode == ok {
			return data, resp.StatusCode, nil
		}
	}
	return data, resp.StatusCode, fmt.Errorf("API %s %s 返回意外状态 %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(data)))
}

func (c *apiClient) ensureBranch(ctx context.Context, projectID, branch, ref string) error {
	endpoint := fmt.Sprintf("/projects/%s/repository/branches?branch=%s&ref=%s",
		url.PathEscape(projectID), url.QueryEscape(branch), url.QueryEscape(ref))
	_, _, err := c.do(ctx, http.MethodPost, endpoint, nil, http.StatusCreated, http.StatusOK, http.StatusBadRequest, http.StatusConflict)
	return err
}

func (c *apiClient) commit(ctx context.Context, projectID, branch, msg string, actions []map[string]string) (string, error) {
	endpoint := fmt.Sprintf("/projects/%s/repository/commits", url.PathEscape(projectID))
	raw, _, err := c.do(ctx, http.MethodPost, endpoint, map[string]any{
		"branch":         branch,
		"commit_message": msg,
		"actions":        actions,
	}, http.StatusCreated, http.StatusOK)
	if err != nil {
		return "", err
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

func (c *apiClient) upsertMR(ctx context.Context, projectID, src, tgt, title, desc string) (int64, bool, error) {
	q := fmt.Sprintf("/projects/%s/merge_requests?state=opened&source_branch=%s&target_branch=%s",
		url.PathEscape(projectID), url.QueryEscape(src), url.QueryEscape(tgt))
	raw, _, err := c.do(ctx, http.MethodGet, q, nil, http.StatusOK)
	if err != nil {
		return 0, false, err
	}
	var existing []struct {
		IID int64 `json:"iid"`
	}
	if err := json.Unmarshal(raw, &existing); err != nil {
		return 0, false, err
	}
	if len(existing) > 0 {
		iid := existing[0].IID
		endpoint := fmt.Sprintf("/projects/%s/merge_requests/%d", url.PathEscape(projectID), iid)
		if _, _, err := c.do(ctx, http.MethodPut, endpoint, map[string]any{
			"title":       title,
			"description": desc,
		}, http.StatusOK); err != nil {
			return 0, false, err
		}
		return iid, false, nil
	}
	endpoint := fmt.Sprintf("/projects/%s/merge_requests", url.PathEscape(projectID))
	cRaw, _, err := c.do(ctx, http.MethodPost, endpoint, map[string]any{
		"source_branch": src,
		"target_branch": tgt,
		"title":         title,
		"description":   desc,
	}, http.StatusCreated, http.StatusOK)
	if err != nil {
		return 0, false, err
	}
	var created struct {
		IID int64 `json:"iid"`
	}
	if err := json.Unmarshal(cRaw, &created); err != nil {
		return 0, false, err
	}
	return created.IID, true, nil
}

// Run 执行指定名称的演进剧本（reset-repos 需通过 fakegit.Server.ResetCorpusRepos 本地调用）。
func Run(ctx context.Context, name string, opts RunOptions) (*RunResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	c := newAPIClient(opts)
	cppFiles, err := corpus.ReadRepoFiles("demo-cpp-motion-ctrl")
	if err != nil {
		return nil, fmt.Errorf("读取 demo-cpp-motion-ctrl 基线文件失败: %w", err)
	}

	switch strings.TrimSpace(name) {
	case "shield-slot-drift":
		orig := string(cppFiles["protocol/json_codec.cpp"])
		var prefix strings.Builder
		prefix.WriteString("// 协议版本标识与诊断常量定义\n")
		for i := 1; i <= 29; i++ {
			fmt.Fprintf(&prefix, "static constexpr int kProtocolCompatTag%02d = %d;\n", i, 100+i)
		}
		updated := prefix.String() + "\n" + orig
		sha, cErr := c.commit(ctx, "1001", "main", "chore(protocol): add protocol compatibility tags", []map[string]string{
			{"action": "update", "file_path": "protocol/json_codec.cpp", "content": updated},
		})
		if cErr != nil {
			return nil, cErr
		}
		return &RunResult{
			Scenario: name,
			Repo:     "demo-cpp-motion-ctrl",
			Details:  map[string]any{"commit_sha": sha, "inserted_lines": 31},
		}, nil

	case "shield-auto-close":
		orig := string(cppFiles["protocol/json_codec.cpp"])
		fixed := strings.Replace(orig,
			"    char* text = cJSON_PrintUnformatted(root);\n    std::string out = (text != nullptr) ? text : \"{}\";\n    cJSON_Delete(root);",
			"    char* text = cJSON_PrintUnformatted(root);\n    std::string out = (text != nullptr) ? text : \"{}\";\n    if (text != nullptr) {\n        std::free(text);\n    }\n    cJSON_Delete(root);",
			1,
		)
		sha, cErr := c.commit(ctx, "1001", "main", "fix(protocol): release serialized json buffer and remove unused helper", []map[string]string{
			{"action": "update", "file_path": "protocol/json_codec.cpp", "content": fixed},
			{"action": "delete", "file_path": "tests/test_protocol_codec.cpp"},
		})
		if cErr != nil {
			return nil, cErr
		}
		return &RunResult{
			Scenario: name,
			Repo:     "demo-cpp-motion-ctrl",
			Details:  map[string]any{"commit_sha": sha, "fixed_file": "protocol/json_codec.cpp"},
		}, nil

	case "shield-mr-debate":
		const branch = "feat/mr-debate-check"
		if err := c.ensureBranch(ctx, "1001", branch, "main"); err != nil {
			return nil, err
		}
		orig := string(cppFiles["sensor/packet_parser.cpp"])
		addition := `
bool ParseFrameBatchTemp(size_t batch_size) {
    char* staging = new char[batch_size];
    if (batch_size < 16) {
        return false;
    }
    staging[0] = 'O';
    delete[] staging;
    return true;
}

bool ParseFrameBatchManaged(size_t batch_size) {
    auto staging = std::make_unique<char[]>(batch_size);
    if (batch_size < 16) {
        return false;
    }
    staging[0] = 'O';
    return true;
}
`
		sha, cErr := c.commit(ctx, "1001", branch, "feat(sensor): add batch frame parsing", []map[string]string{
			{"action": "update", "file_path": "sensor/packet_parser.cpp", "content": orig + addition},
		})
		if cErr != nil {
			return nil, cErr
		}
		iid, created, mErr := c.upsertMR(ctx, "1001", branch, "main", "feat(sensor): 批量帧解析接口", "新增批量帧解析函数并补充 RAII 版本。")
		if mErr != nil {
			return nil, mErr
		}
		return &RunResult{
			Scenario: name,
			Repo:     "demo-cpp-motion-ctrl",
			Details:  map[string]any{"branch": branch, "commit_sha": sha, "mr_iid": iid, "mr_created": created},
		}, nil

	case "archdoc-code-drift":
		origProto := string(cppFiles["pg/motion_ctrl.proto"])
		newProto := strings.Replace(origProto,
			"  rpc GetAxisStatus(AxisStatusRequest) returns (AxisStatusResponse);\n}",
			"  rpc GetAxisStatus(AxisStatusRequest) returns (AxisStatusResponse);\n  rpc HomeAllAxes(AxisStatusRequest) returns (AxisMoveResponse);\n}",
			1,
		)
		origAxisHpp := string(cppFiles["motion/axis_controller.hpp"])
		newAxisHpp := strings.Replace(origAxisHpp,
			"    void EmergencyStop();",
			"    void EmergencyStop();\n    bool HomeAll();",
			1,
		)
		sha, cErr := c.commit(ctx, "1001", "main", "feat(diagnostics): add diagnostics module and HomeAllAxes RPC", []map[string]string{
			{"action": "update", "file_path": "pg/motion_ctrl.proto", "content": newProto},
			{"action": "update", "file_path": "motion/axis_controller.hpp", "content": newAxisHpp},
			{"action": "create", "file_path": "diagnostics/health_probe.hpp", "content": "#pragma once\nnamespace diagnostics { bool CheckAxisHealth(); }\n"},
			{"action": "create", "file_path": "diagnostics/health_probe.cpp", "content": "#include \"diagnostics/health_probe.hpp\"\nnamespace diagnostics { bool CheckAxisHealth() { return true; } }\n"},
			{"action": "create", "file_path": "diagnostics/report_writer.cpp", "content": "#include \"diagnostics/health_probe.hpp\"\nnamespace diagnostics { int ExportHealthCode() { return CheckAxisHealth() ? 0 : 1; } }\n"},
		})
		if cErr != nil {
			return nil, cErr
		}
		return &RunResult{
			Scenario: name,
			Repo:     "demo-cpp-motion-ctrl",
			Details:  map[string]any{"commit_sha": sha, "added_module": "diagnostics"},
		}, nil

	case "archdoc-writeback-check":
		const branch = "archdoc/sync-demo"
		if err := c.ensureBranch(ctx, "1001", branch, "main"); err != nil {
			return nil, err
		}
		sha, cErr := c.commit(ctx, "1001", branch, "docs(arch): sync generated architecture docs", []map[string]string{
			{"action": "create", "file_path": "docs/arch/system-architecture.md", "content": "# 系统架构总览\n\n包含 motion / sensor / protocol / config 四大模块。\n"},
		})
		if cErr != nil {
			return nil, cErr
		}
		iid1, created1, err := c.upsertMR(ctx, "1001", branch, "main", "docs(arch): 架构文档自动回写", "由 code-archdoc 自动生成（首次提交）。")
		if err != nil {
			return nil, err
		}
		iid2, created2, err := c.upsertMR(ctx, "1001", branch, "main", "docs(arch): 架构文档自动回写（幂等更新）", "由 code-archdoc 自动更新（应复用同一 MR）。")
		if err != nil {
			return nil, err
		}
		return &RunResult{
			Scenario: name,
			Repo:     "demo-cpp-motion-ctrl",
			Details: map[string]any{
				"branch":     branch,
				"commit_sha": sha,
				"first_iid":  iid1,
				"first_new":  created1,
				"second_iid": iid2,
				"second_new": created2,
				"idempotent": iid1 == iid2 && !created2,
			},
		}, nil

	case "pipeline-noncomply":
		gwFiles, gErr := corpus.ReadRepoFiles("demo-trade-order-gateway")
		if gErr != nil {
			return nil, gErr
		}
		const branch = "feat/order-proto-update"
		if err := c.ensureBranch(ctx, "1002", branch, "main"); err != nil {
			return nil, err
		}
		origProto := string(gwFiles["pg/order.proto"])
		newProto := strings.Replace(origProto, "string channel = 4;", "string channel = 4;\n  string coupon_code = 5;", 1)
		sha, cErr := c.commit(ctx, "1002", branch, "feat(proto): add coupon_code to CreateOrderRequest", []map[string]string{
			{"action": "update", "file_path": "pg/order.proto", "content": newProto},
		})
		if cErr != nil {
			return nil, cErr
		}
		iid, created, mErr := c.upsertMR(ctx, "1002", branch, "main", "feat(proto): 订单接口新增优惠码字段", "变更 pg/order.proto，触发接口看护告警。")
		if mErr != nil {
			return nil, mErr
		}
		return &RunResult{
			Scenario: name,
			Repo:     "demo-trade-order-gateway",
			Details:  map[string]any{"branch": branch, "commit_sha": sha, "mr_iid": iid, "mr_created": created},
		}, nil

	case "contract-multi-impl-drift":
		wxFiles, wErr := corpus.ReadRepoFiles("demo-trade-payment-wechat")
		if wErr != nil {
			return nil, wErr
		}
		const branch = "feat/wechat-proto-v2"
		if err := c.ensureBranch(ctx, "1008", branch, "main"); err != nil {
			return nil, err
		}
		origProto := string(wxFiles["pg/payment.proto"])
		newProto := strings.Replace(origProto, "string channel = 3;", "string channel = 3;\n  string open_id = 4;", 1)
		sha, cErr := c.commit(ctx, "1008", branch, "feat(proto): add open_id to ChargeRequest in wechat impl", []map[string]string{
			{"action": "update", "file_path": "pg/payment.proto", "content": newProto},
		})
		if cErr != nil {
			return nil, cErr
		}
		iid, created, mErr := c.upsertMR(ctx, "1008", branch, "main", "feat(proto): 微信支付新增 open_id 字段", "仅修改微信实现仓共享契约，支付宝仓保持 v1，用于跨仓契约分歧演练。")
		if mErr != nil {
			return nil, mErr
		}
		return &RunResult{
			Scenario: name,
			Repo:     "demo-trade-payment-wechat",
			Details:  map[string]any{"branch": branch, "commit_sha": sha, "mr_iid": iid, "mr_created": created},
		}, nil

	default:
		return nil, fmt.Errorf("未知剧本 %q，请运行 code-sandbox list-scenarios 查看可用列表", name)
	}
}
