package fakegit

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CommitAction 描述单次 Commits API 原子操作中的单个文件变更。
type CommitAction struct {
	Action   string `json:"action"` // create | update | delete
	FilePath string `json:"file_path"`
	Content  string `json:"content,omitempty"`
}

// BranchInfo 描述真实裸仓分支信息。
type BranchInfo struct {
	Name      string     `json:"name"`
	Protected bool       `json:"protected"`
	Merged    bool       `json:"merged"`
	Default   bool       `json:"default"`
	Commit    CommitHead `json:"commit"`
}

// CommitHead 描述分支最新提交摘要。
type CommitHead struct {
	ID      string `json:"id"`
	ShortID string `json:"short_id"`
	Message string `json:"message"`
}

// FileChange 描述 MR diff 的文件变更条目。
type FileChange struct {
	OldPath     string `json:"old_path"`
	NewPath     string `json:"new_path"`
	NewFile     bool   `json:"new_file"`
	DeletedFile bool   `json:"deleted_file"`
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_AUTHOR_NAME=Sandbox Bot",
		"GIT_AUTHOR_EMAIL=sandbox@code-sandbox.local",
		"GIT_COMMITTER_NAME=Sandbox Bot",
		"GIT_COMMITTER_EMAIL=sandbox@code-sandbox.local",
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s failed: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(out.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

func initBareRepo(bareDir string) error {
	if err := os.MkdirAll(filepath.Dir(bareDir), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(bareDir, "HEAD")); err == nil {
		return nil
	}
	if _, err := runGit("", "init", "--bare", "-b", "main", bareDir); err != nil {
		return err
	}
	if _, err := runGit(bareDir, "config", "http.receivepack", "true"); err != nil {
		return err
	}
	if _, err := runGit(bareDir, "config", "uploadpack.allowFilter", "true"); err != nil {
		return err
	}
	return nil
}

func seedBareRepoFiles(bareDir string, files map[string][]byte, defaultBranch, commitMsg, tagName string) error {
	tmpDir, err := os.MkdirTemp("", "code-sandbox-seed-*")
	if err != nil {
		return err
	}
	defer func() {
		if rmErr := os.RemoveAll(tmpDir); rmErr != nil {
			log.Printf("[fakegit] 清理临时播种目录失败 (%s): %v", tmpDir, rmErr)
		}
	}()

	if _, err := runGit(tmpDir, "init", "-b", defaultBranch); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "config", "user.name", "Sandbox Bot"); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "config", "user.email", "sandbox@code-sandbox.local"); err != nil {
		return err
	}
	for rel, content := range files {
		cleanRel, safeErr := validateSafeRelPath(rel)
		if safeErr != nil {
			return safeErr
		}
		target := filepath.Join(tmpDir, filepath.FromSlash(cleanRel))
		if mkErr := os.MkdirAll(filepath.Dir(target), 0o755); mkErr != nil {
			return mkErr
		}
		if wrErr := os.WriteFile(target, content, 0o644); wrErr != nil {
			return wrErr
		}
	}
	if _, err := runGit(tmpDir, "add", "-A"); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "commit", "--allow-empty", "-m", commitMsg); err != nil {
		return err
	}
	if tagName != "" {
		if _, err := runGit(tmpDir, "tag", "-f", tagName); err != nil {
			return err
		}
	}
	if _, err := runGit(tmpDir, "remote", "add", "origin", bareDir); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "push", "--force", "origin", defaultBranch); err != nil {
		return err
	}
	if tagName != "" {
		if _, err := runGit(tmpDir, "push", "--force", "origin", "refs/tags/"+tagName); err != nil {
			return err
		}
	}
	if _, err := runGit(bareDir, "symbolic-ref", "HEAD", "refs/heads/"+defaultBranch); err != nil {
		return err
	}
	return nil
}

func seedNonCompliantBranches(bareDir string) error {
	// 1. 已合并陈旧分支 feature/legacy-promo
	tmpDir, err := os.MkdirTemp("", "code-sandbox-stale-*")
	if err != nil {
		return err
	}
	defer func() {
		if rmErr := os.RemoveAll(tmpDir); rmErr != nil {
			log.Printf("[fakegit] 清理临时陈旧分支目录失败: %v", rmErr)
		}
	}()

	if _, err := runGit("", "clone", bareDir, tmpDir); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "config", "user.name", "Sandbox Bot"); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "config", "user.email", "sandbox@code-sandbox.local"); err != nil {
		return err
	}
	mainSHA, err := runGit(tmpDir, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if _, err := runGit(bareDir, "update-ref", "refs/heads/feature/legacy-promo", mainSHA); err != nil {
		return err
	}

	// 2. 未合并陈旧分支 wip/abandoned-refund
	if _, err := runGit(tmpDir, "checkout", "-b", "wip/abandoned-refund"); err != nil {
		return err
	}
	noteFile := filepath.Join(tmpDir, "docs", "draft-refund.md")
	if err := os.MkdirAll(filepath.Dir(noteFile), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(noteFile, []byte("# 退款流程草稿\n\n待确认幂等策略。\n"), 0o644); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "add", "docs/draft-refund.md"); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "commit", "-m", "docs: add refund draft notes"); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "push", "--force", "origin", "wip/abandoned-refund"); err != nil {
		return err
	}
	return nil
}

func validateSafeRelPath(raw string) (string, error) {
	cleaned := filepath.ToSlash(filepath.Clean(strings.TrimSpace(raw)))
	cleaned = strings.TrimPrefix(cleaned, "./")
	if cleaned == "" || cleaned == "." || strings.HasPrefix(cleaned, "/") || strings.HasPrefix(cleaned, "..") || strings.Contains(cleaned, "/../") {
		return "", fmt.Errorf("非法文件路径: %q", raw)
	}
	return cleaned, nil
}

func listBranches(bareDir, defaultBranch string, protectedSet map[string]bool) ([]BranchInfo, error) {
	out, err := runGit(bareDir, "for-each-ref", "--format=%(refname:short)|%(objectname)|%(subject)", "refs/heads")
	if err != nil {
		return nil, err
	}
	mergedSet := make(map[string]bool)
	if mergedOut, mErr := runGit(bareDir, "branch", "--merged", defaultBranch); mErr == nil {
		for _, line := range strings.Split(mergedOut, "\n") {
			name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "*"))
			if name != "" {
				mergedSet[name] = true
			}
		}
	}
	if strings.TrimSpace(out) == "" {
		return []BranchInfo{}, nil
	}
	lines := strings.Split(out, "\n")
	res := make([]BranchInfo, 0, len(lines))
	for _, line := range lines {
		parts := strings.SplitN(line, "|", 3)
		if len(parts) < 2 {
			continue
		}
		name := parts[0]
		sha := parts[1]
		msg := ""
		if len(parts) == 3 {
			msg = parts[2]
		}
		short := sha
		if len(short) > 8 {
			short = short[:8]
		}
		res = append(res, BranchInfo{
			Name:      name,
			Protected: protectedSet[name],
			Merged:    mergedSet[name],
			Default:   name == defaultBranch,
			Commit: CommitHead{
				ID:      sha,
				ShortID: short,
				Message: msg,
			},
		})
	}
	return res, nil
}

func branchExists(bareDir, branch string) bool {
	_, err := runGit(bareDir, "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	return err == nil
}

func createBranch(bareDir, branch, ref string) error {
	if strings.TrimSpace(ref) == "" {
		ref = "main"
	}
	sha, err := runGit(bareDir, "rev-parse", "--verify", ref)
	if err != nil {
		return fmt.Errorf("未找到源引用 %q: %w", ref, err)
	}
	_, err = runGit(bareDir, "update-ref", "refs/heads/"+branch, sha)
	return err
}

func deleteBranch(bareDir, branch string) error {
	_, err := runGit(bareDir, "update-ref", "-d", "refs/heads/"+branch)
	return err
}

func commitFilesToBare(bareDir, branch, startBranch, message string, actions []CommitAction) (CommitHead, error) {
	tmpDir, err := os.MkdirTemp("", "code-sandbox-commit-*")
	if err != nil {
		return CommitHead{}, err
	}
	defer func() {
		if rmErr := os.RemoveAll(tmpDir); rmErr != nil {
			log.Printf("[fakegit] 清理临时提交目录失败: %v", rmErr)
		}
	}()

	cloneRef := branch
	createNew := !branchExists(bareDir, branch)
	if createNew {
		if strings.TrimSpace(startBranch) != "" {
			cloneRef = startBranch
		} else {
			cloneRef = "main"
		}
	}

	if _, err := runGit("", "clone", "--branch", cloneRef, bareDir, tmpDir); err != nil {
		return CommitHead{}, err
	}
	if _, err := runGit(tmpDir, "config", "user.name", "Sandbox Bot"); err != nil {
		return CommitHead{}, err
	}
	if _, err := runGit(tmpDir, "config", "user.email", "sandbox@code-sandbox.local"); err != nil {
		return CommitHead{}, err
	}
	if createNew {
		if _, err := runGit(tmpDir, "checkout", "-b", branch); err != nil {
			return CommitHead{}, err
		}
	}

	for _, act := range actions {
		cleanPath, safeErr := validateSafeRelPath(act.FilePath)
		if safeErr != nil {
			return CommitHead{}, safeErr
		}
		target := filepath.Join(tmpDir, filepath.FromSlash(cleanPath))
		switch strings.ToLower(strings.TrimSpace(act.Action)) {
		case "create", "update", "":
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return CommitHead{}, err
			}
			if err := os.WriteFile(target, []byte(act.Content), 0o644); err != nil {
				return CommitHead{}, err
			}
			if _, err := runGit(tmpDir, "add", cleanPath); err != nil {
				return CommitHead{}, err
			}
		case "delete":
			if rmErr := os.Remove(target); rmErr != nil && !os.IsNotExist(rmErr) {
				return CommitHead{}, rmErr
			}
			if _, err := runGit(tmpDir, "rm", "-f", "--ignore-unmatch", cleanPath); err != nil {
				return CommitHead{}, err
			}
		default:
			return CommitHead{}, fmt.Errorf("不支持的 commit action: %q", act.Action)
		}
	}

	if _, err := runGit(tmpDir, "commit", "--allow-empty", "-m", message); err != nil {
		return CommitHead{}, err
	}
	sha, err := runGit(tmpDir, "rev-parse", "HEAD")
	if err != nil {
		return CommitHead{}, err
	}
	if _, err := runGit(tmpDir, "push", "origin", "HEAD:refs/heads/"+branch); err != nil {
		return CommitHead{}, err
	}
	short := sha
	if len(short) > 8 {
		short = short[:8]
	}
	return CommitHead{ID: sha, ShortID: short, Message: message}, nil
}

func diffChanges(bareDir, targetBranch, sourceBranch string) ([]FileChange, error) {
	out, err := runGit(bareDir, "diff", "--name-status", targetBranch+"..."+sourceBranch)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out) == "" {
		return []FileChange{}, nil
	}
	var changes []FileChange
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) < 2 {
			continue
		}
		status := fields[0]
		switch {
		case strings.HasPrefix(status, "A"):
			changes = append(changes, FileChange{OldPath: fields[1], NewPath: fields[1], NewFile: true})
		case strings.HasPrefix(status, "D"):
			changes = append(changes, FileChange{OldPath: fields[1], NewPath: fields[1], DeletedFile: true})
		case strings.HasPrefix(status, "R") && len(fields) >= 3:
			changes = append(changes, FileChange{OldPath: fields[1], NewPath: fields[2]})
		default:
			changes = append(changes, FileChange{OldPath: fields[1], NewPath: fields[1]})
		}
	}
	return changes, nil
}

func mergeBranches(bareDir, sourceBranch, targetBranch, message string) error {
	tmpDir, err := os.MkdirTemp("", "code-sandbox-merge-*")
	if err != nil {
		return err
	}
	defer func() {
		if rmErr := os.RemoveAll(tmpDir); rmErr != nil {
			log.Printf("[fakegit] 清理临时合并目录失败: %v", rmErr)
		}
	}()

	if _, err := runGit("", "clone", "--branch", targetBranch, bareDir, tmpDir); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "config", "user.name", "Sandbox Bot"); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "config", "user.email", "sandbox@code-sandbox.local"); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "merge", "--no-ff", "-m", message, "origin/"+sourceBranch); err != nil {
		return err
	}
	if _, err := runGit(tmpDir, "push", "origin", "HEAD:refs/heads/"+targetBranch); err != nil {
		return err
	}
	return nil
}

func resetRepoToTag(bareDir, defaultBranch, tagName string) error {
	sha, err := runGit(bareDir, "rev-parse", "--verify", "refs/tags/"+tagName+"^{commit}")
	if err != nil {
		return fmt.Errorf("未找到标签 %q: %w", tagName, err)
	}
	if _, err := runGit(bareDir, "update-ref", "refs/heads/"+defaultBranch, sha); err != nil {
		return err
	}
	return nil
}
