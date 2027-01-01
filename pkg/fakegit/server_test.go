package fakegit

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) (*Server, *httptest.Server) {
	t.Helper()
	dataDir := t.TempDir()
	var ts *httptest.Server
	srv, err := NewServer(Options{
		DataDir:       dataDir,
		PublicBaseURL: "http://127.0.0.1:0",
	})
	if err != nil {
		t.Fatalf("NewServer 失败: %v", err)
	}
	ts = httptest.NewServer(srv)
	srv.publicBaseURL = ts.URL
	t.Cleanup(ts.Close)
	if err := srv.EnsureCorpusRepos(); err != nil {
		t.Fatalf("EnsureCorpusRepos 失败: %v", err)
	}
	return srv, ts
}

func doJSONReq(t *testing.T, client *http.Client, method, url string, body any) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body 失败: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("NewRequest 失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("HTTP %s %s 失败: %v", method, url, err)
	}
	defer func() {
		if cErr := resp.Body.Close(); cErr != nil {
			t.Errorf("关闭响应体失败: %v", cErr)
		}
	}()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("读取响应失败: %v", err)
	}
	return resp.StatusCode, data
}

func TestGitSmartHTTPCloneAndLsRemote(t *testing.T) {
	_, ts := newTestServer(t)
	repoURL := ts.URL + "/sandbox/demo-cpp-motion-ctrl.git"

	out, err := exec.Command("git", "ls-remote", repoURL).CombinedOutput()
	if err != nil {
		t.Fatalf("git ls-remote 失败: %v\n%s", err, string(out))
	}
	if !strings.Contains(string(out), "refs/heads/main") || !strings.Contains(string(out), "refs/tags/sandbox-v1") {
		t.Fatalf("ls-remote 输出缺少 main 或 sandbox-v1: %s", string(out))
	}

	cloneDir := filepath.Join(t.TempDir(), "demo-cpp-motion-ctrl")
	if out, err := exec.Command("git", "clone", "--depth", "1", repoURL, cloneDir).CombinedOutput(); err != nil {
		t.Fatalf("git clone 失败: %v\n%s", err, string(out))
	}
	if _, err := os.Stat(filepath.Join(cloneDir, "protocol", "json_codec.cpp")); err != nil {
		t.Fatalf("克隆产物缺少预期文件: %v", err)
	}
}

func TestGitLabV4WritebackAndMRFlow(t *testing.T) {
	_, ts := newTestServer(t)
	client := ts.Client()

	// 1. 建分支（兼容 query 参数格式）
	code, body := doJSONReq(t, client, http.MethodPost, ts.URL+"/api/v4/projects/1001/repository/branches?branch=archdoc/sync-test&ref=main", nil)
	if code != http.StatusCreated {
		t.Fatalf("建分支失败: %d %s", code, string(body))
	}

	// 重复建分支返 400（幂等识别）
	code, _ = doJSONReq(t, client, http.MethodPost, ts.URL+"/api/v4/projects/1001/repository/branches?branch=archdoc/sync-test&ref=main", nil)
	if code != http.StatusBadRequest {
		t.Fatalf("重复建分支应返回 400，实际 %d", code)
	}

	// 2. 原子多文件提交
	code, body = doJSONReq(t, client, http.MethodPost, ts.URL+"/api/v4/projects/1001/repository/commits", map[string]any{
		"branch":         "archdoc/sync-test",
		"commit_message": "docs: sync archdoc",
		"actions": []map[string]string{
			{"action": "create", "file_path": "docs/arch/overview.md", "content": "# Overview\n"},
		},
	})
	if code != http.StatusCreated {
		t.Fatalf("提交文件失败: %d %s", code, string(body))
	}

	// 3. 创建 MR 并查询真实 git diff changes
	code, body = doJSONReq(t, client, http.MethodPost, ts.URL+"/api/v4/projects/1001/merge_requests", map[string]any{
		"source_branch": "archdoc/sync-test",
		"target_branch": "main",
		"title":         "docs: archdoc sync",
	})
	if code != http.StatusCreated {
		t.Fatalf("创建 MR 失败: %d %s", code, string(body))
	}
	var mr MergeRequest
	if err := json.Unmarshal(body, &mr); err != nil {
		t.Fatalf("解析 MR 失败: %v", err)
	}

	code, body = doJSONReq(t, client, http.MethodGet, ts.URL+"/api/v4/projects/1001/merge_requests/1/changes", nil)
	if code != http.StatusOK || !strings.Contains(string(body), "docs/arch/overview.md") {
		t.Fatalf("查询 MR changes 异常: %d %s", code, string(body))
	}

	// 4. 发表评论
	code, body = doJSONReq(t, client, http.MethodPost, ts.URL+"/api/v4/projects/1001/merge_requests/1/notes", map[string]any{
		"body": "automated review note",
	})
	if code != http.StatusCreated || !strings.Contains(string(body), "automated review note") {
		t.Fatalf("发表 MR note 失败: %d %s", code, string(body))
	}

	// 5. 校验 12 个内置靶场仓（9 业务仓 + 3 联邦文档仓）均已初始化，且 1002 / 1008 均预置陈旧测试分支
	code, body = doJSONReq(t, client, http.MethodGet, ts.URL+"/api/v4/projects", nil)
	if code != http.StatusOK {
		t.Fatalf("查询项目列表失败: %d %s", code, string(body))
	}
	var projects []map[string]any
	if err := json.Unmarshal(body, &projects); err != nil || len(projects) != 12 {
		t.Fatalf("期望 12 个靶场仓，实际 %d (err=%v)", len(projects), err)
	}
	for _, escaped := range []string{"sandbox%2Fdemo-trade-order-gateway", "sandbox%2Fdemo-trade-payment-wechat"} {
		code, body = doJSONReq(t, client, http.MethodGet, ts.URL+"/api/v4/projects/"+escaped+"/repository/branches", nil)
		if code != http.StatusOK || !strings.Contains(string(body), "feature/legacy-promo") || !strings.Contains(string(body), "wip/abandoned-refund") {
			t.Fatalf("查询 %s 分支异常: %d %s", escaped, code, string(body))
		}
	}
	// 校验 L1 文档仓可查询分支
	code, body = doJSONReq(t, client, http.MethodGet, ts.URL+"/api/v4/projects/1101/repository/branches", nil)
	if code != http.StatusOK || !strings.Contains(string(body), `"main"`) {
		t.Fatalf("查询 archdoc-system 分支异常: %d %s", code, string(body))
	}

	// 6. 验证 Mock 外部通知接收器
	code, _ = doJSONReq(t, client, http.MethodPost, ts.URL+"/_mock/notify/email", map[string]string{"to": "dev@sandbox.local"})
	if code != http.StatusOK {
		t.Fatalf("mock notify 失败: %d", code)
	}
	code, body = doJSONReq(t, client, http.MethodGet, ts.URL+"/_mock/events", nil)
	if code != http.StatusOK || !strings.Contains(string(body), "dev@sandbox.local") {
		t.Fatalf("mock events 查询异常: %d %s", code, string(body))
	}
	if mr.IID != 1 {
		t.Fatalf("期望 MR IID=1，实际 %d", mr.IID)
	}
}
