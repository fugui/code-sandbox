package evaluator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TruthFinding 描述 benchmarks/truth.json 中单条 TP/TN 真值记录。
type TruthFinding struct {
	ID               string `json:"id"`
	Kind             string `json:"kind"` // TP | TN
	Repo             string `json:"repo"`
	File             string `json:"file"`
	Symbol           string `json:"symbol"`
	LineStart        int    `json:"line_start"`
	LineEnd          int    `json:"line_end"`
	Task             string `json:"task"`
	Category         string `json:"category"`
	DefenseDimension string `json:"defense_dimension,omitempty"`
}

// TruthSet 描述完整外置真值清单。
type TruthSet struct {
	Version  string         `json:"version"`
	Findings []TruthFinding `json:"findings"`
}

// ReportedIssue 描述待评测报告中归一化后的缺陷项（兼容常见 code-shield JSON 导出）。
type ReportedIssue struct {
	Repo     string `json:"repo"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Task     string `json:"task"`
	Category string `json:"category"`
	Title    string `json:"title"`
}

// Report 描述评测汇总指标。
type Report struct {
	TotalTP           int      `json:"total_tp"`
	MatchedTP         int      `json:"matched_tp"`
	MissedFN          int      `json:"missed_fn"`
	TotalTN           int      `json:"total_tn"`
	FalsePositiveOnTN int      `json:"false_positive_on_tn"`
	SuppressedTN      int      `json:"suppressed_tn"`
	UnmatchedReported int      `json:"unmatched_reported"`
	Precision         float64  `json:"precision"`
	Recall            float64  `json:"recall"`
	FPSuppressionRate float64  `json:"fp_suppression_rate"`
	MissedIDs         []string `json:"missed_ids,omitempty"`
	ViolatedTNIDs     []string `json:"violated_tn_ids,omitempty"`
}

// LoadTruth 从磁盘读取 truth.json。
func LoadTruth(path string) (*TruthSet, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取真值文件失败: %w", err)
	}
	var ts TruthSet
	if err := json.Unmarshal(raw, &ts); err != nil {
		return nil, fmt.Errorf("解析真值 JSON 失败: %w", err)
	}
	return &ts, nil
}

// LoadReportedIssues 兼容数组或 {issues|defects|findings: [...]} 结构的 JSON 报告。
func LoadReportedIssues(path string) ([]ReportedIssue, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取报告文件失败: %w", err)
	}
	return ParseReportedIssues(raw)
}

// ParseReportedIssues 解析字节形式的缺陷报告 JSON。
func ParseReportedIssues(raw []byte) ([]ReportedIssue, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return []ReportedIssue{}, nil
	}
	type rawItem struct {
		Repo     string `json:"repo"`
		RepoName string `json:"repo_name"`
		File     string `json:"file"`
		FilePath string `json:"file_path"`
		Path     string `json:"path"`
		Line     int    `json:"line"`
		LineNo   int    `json:"line_no"`
		Task     string `json:"task"`
		TaskName string `json:"task_name"`
		Category string `json:"category"`
		Title    string `json:"title"`
	}
	var items []rawItem
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
			return nil, err
		}
	} else {
		var env struct {
			Issues   []rawItem `json:"issues"`
			Defects  []rawItem `json:"defects"`
			Findings []rawItem `json:"findings"`
		}
		if err := json.Unmarshal([]byte(trimmed), &env); err != nil {
			return nil, err
		}
		switch {
		case len(env.Issues) > 0:
			items = env.Issues
		case len(env.Defects) > 0:
			items = env.Defects
		default:
			items = env.Findings
		}
	}
	out := make([]ReportedIssue, 0, len(items))
	for _, it := range items {
		repo := firstNonEmpty(it.Repo, it.RepoName)
		file := firstNonEmpty(it.File, it.FilePath, it.Path)
		line := it.Line
		if line == 0 {
			line = it.LineNo
		}
		task := firstNonEmpty(it.Task, it.TaskName)
		out = append(out, ReportedIssue{
			Repo:     repo,
			File:     normalizePath(file),
			Line:     line,
			Task:     strings.TrimSpace(task),
			Category: strings.TrimSpace(it.Category),
			Title:    strings.TrimSpace(it.Title),
		})
	}
	return out, nil
}

// Evaluate 基于文件后缀、可选仓/任务名及行号窗口（默认 ±15 行）计算评测指标。
func Evaluate(truth *TruthSet, reported []ReportedIssue, lineTolerance int) Report {
	if lineTolerance <= 0 {
		lineTolerance = 15
	}
	used := make([]bool, len(reported))
	var rep Report

	for _, tf := range truth.Findings {
		matchIdx := findMatch(tf, reported, used, lineTolerance)
		if strings.EqualFold(tf.Kind, "TP") {
			rep.TotalTP++
			if matchIdx >= 0 {
				rep.MatchedTP++
				used[matchIdx] = true
			} else {
				rep.MissedFN++
				rep.MissedIDs = append(rep.MissedIDs, tf.ID)
			}
		} else if strings.EqualFold(tf.Kind, "TN") {
			rep.TotalTN++
			if matchIdx >= 0 {
				rep.FalsePositiveOnTN++
				rep.ViolatedTNIDs = append(rep.ViolatedTNIDs, tf.ID)
				used[matchIdx] = true
			} else {
				rep.SuppressedTN++
			}
		}
	}
	for _, u := range used {
		if !u {
			rep.UnmatchedReported++
		}
	}

	if rep.TotalTP > 0 {
		rep.Recall = float64(rep.MatchedTP) / float64(rep.TotalTP)
	}
	if denom := rep.MatchedTP + rep.FalsePositiveOnTN + rep.UnmatchedReported; denom > 0 {
		rep.Precision = float64(rep.MatchedTP) / float64(denom)
	}
	if rep.TotalTN > 0 {
		rep.FPSuppressionRate = float64(rep.SuppressedTN) / float64(rep.TotalTN)
	}
	return rep
}

func findMatch(tf TruthFinding, reported []ReportedIssue, used []bool, tol int) int {
	wantFile := normalizePath(tf.File)
	for i, ri := range reported {
		if used[i] {
			continue
		}
		if ri.Repo != "" && tf.Repo != "" && !strings.EqualFold(ri.Repo, tf.Repo) {
			continue
		}
		if ri.Task != "" && tf.Task != "" && !strings.EqualFold(ri.Task, tf.Task) {
			continue
		}
		gotFile := normalizePath(ri.File)
		if gotFile != wantFile && !strings.HasSuffix(gotFile, "/"+wantFile) {
			continue
		}
		if ri.Line > 0 && tf.LineStart > 0 && tf.LineEnd > 0 {
			if ri.Line < tf.LineStart-tol || ri.Line > tf.LineEnd+tol {
				continue
			}
		}
		return i
	}
	return -1
}

func normalizePath(p string) string {
	cleaned := filepath.ToSlash(filepath.Clean(strings.TrimSpace(p)))
	return strings.TrimPrefix(cleaned, "./")
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}
