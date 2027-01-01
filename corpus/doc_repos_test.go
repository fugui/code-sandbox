package corpus

import (
	"path"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type frontmatterCheck struct {
	ID        string   `yaml:"id"`
	Layer     string   `yaml:"layer"`
	Subsystem string   `yaml:"subsystem"`
	Service   string   `yaml:"service"`
	DocKind   string   `yaml:"doc_kind"`
	Status    string   `yaml:"status"`
	Owner     string   `yaml:"owner"`
	DependsOn []string `yaml:"depends_on"`
}

func TestDocReposFrontmatterAndYAML(t *testing.T) {
	validLayers := map[string]bool{"system": true, "subsystem": true, "service": true, "module": true, "group": true}
	validKinds := map[string]bool{"architecture": true, "contract": true, "runbook": true, "adr": true, "proposal": true, "standard": true}
	validStatuses := map[string]bool{"draft": true, "active": true, "implemented": true, "deprecated": true, "superseded": true, "imported": true}

	docRepos := []string{"archdoc-system", "archdoc-product", "archdoc-subsystem-motion"}
	seenIDs := make(map[string]string)

	for _, repo := range docRepos {
		files, err := ReadRepoFiles(repo)
		if err != nil {
			t.Fatalf("读取文档仓 %s 失败: %v", repo, err)
		}
		if _, hasAgents := files["AGENTS.md"]; !hasAgents {
			t.Fatalf("文档仓 %s 缺少 AGENTS.md", repo)
		}
		for rel, raw := range files {
			text := string(raw)
			base := path.Base(rel)
			if strings.HasSuffix(rel, ".yaml") || strings.HasSuffix(rel, ".yml") {
				var anyYAML map[string]any
				if yErr := yaml.Unmarshal(raw, &anyYAML); yErr != nil {
					t.Fatalf("%s/%s YAML 解析失败: %v", repo, rel, yErr)
				}
				continue
			}
			if !strings.HasSuffix(rel, ".md") {
				continue
			}
			if strings.EqualFold(base, "AGENTS.md") {
				lines := strings.Count(strings.TrimSpace(text), "\n") + 1
				if lines > 100 {
					t.Fatalf("%s/%s 行数超限: %d > 100", repo, rel, lines)
				}
				continue
			}
			if strings.EqualFold(base, "README.md") {
				continue
			}
			if !strings.HasPrefix(text, "---\n") {
				t.Fatalf("%s/%s 缺少 YAML Frontmatter", repo, rel)
			}
			rest := text[len("---\n"):]
			endIdx := strings.Index(rest, "\n---\n")
			if endIdx < 0 {
				t.Fatalf("%s/%s Frontmatter 缺少闭合行", repo, rel)
			}
			var fm frontmatterCheck
			if err := yaml.Unmarshal([]byte(rest[:endIdx]), &fm); err != nil {
				t.Fatalf("%s/%s Frontmatter 解析失败: %v", repo, rel, err)
			}
			if !strings.HasPrefix(fm.ID, "doc://") {
				t.Fatalf("%s/%s id 非法: %q", repo, rel, fm.ID)
			}
			if prev, dup := seenIDs[fm.ID]; dup {
				t.Fatalf("重复的文档逻辑 ID %q: %s 与 %s/%s", fm.ID, prev, repo, rel)
			}
			seenIDs[fm.ID] = repo + "/" + rel
			if !validLayers[fm.Layer] {
				t.Fatalf("%s/%s layer 非法: %q", repo, rel, fm.Layer)
			}
			if !validKinds[fm.DocKind] {
				t.Fatalf("%s/%s doc_kind 非法: %q", repo, rel, fm.DocKind)
			}
			if !validStatuses[fm.Status] {
				t.Fatalf("%s/%s status 非法: %q", repo, rel, fm.Status)
			}
			if strings.TrimSpace(fm.Subsystem) == "" || strings.TrimSpace(fm.Owner) == "" {
				t.Fatalf("%s/%s subsystem 或 owner 为空: %+v", repo, rel, fm)
			}
		}
	}
}
