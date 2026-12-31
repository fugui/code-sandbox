package scenarios

import (
	"context"
	"net/http/httptest"
	"testing"

	"code-sandbox/pkg/fakegit"
)

func TestScenariosAgainstFakeGit(t *testing.T) {
	srv, err := fakegit.NewServer(fakegit.Options{
		DataDir:       t.TempDir(),
		PublicBaseURL: "http://127.0.0.1:0",
	})
	if err != nil {
		t.Fatalf("NewServer 失败: %v", err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	if err := srv.EnsureCorpusRepos(); err != nil {
		t.Fatalf("EnsureCorpusRepos 失败: %v", err)
	}

	opts := RunOptions{APIBaseURL: ts.URL + "/api/v4", Token: "test-token", HTTPClient: ts.Client()}
	ctx := context.Background()

	// 验证全部 7 个 API 演进剧本
	for _, sc := range []string{"archdoc-writeback-check", "shield-mr-debate", "shield-slot-drift", "archdoc-code-drift", "shield-auto-close", "pipeline-noncomply", "contract-multi-impl-drift"} {
		res, rErr := Run(ctx, sc, opts)
		if rErr != nil {
			t.Fatalf("剧本 %s 执行失败: %v", sc, rErr)
		}
		if sc == "archdoc-writeback-check" {
			if idem, _ := res.Details["idempotent"].(bool); !idem {
				t.Fatalf("archdoc-writeback-check 未满足幂等 Upsert MR: %+v", res.Details)
			}
		}
	}

	// 验证回滚剧本
	if err := srv.ResetCorpusRepos(); err != nil {
		t.Fatalf("ResetCorpusRepos 失败: %v", err)
	}
}
