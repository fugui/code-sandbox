package evaluator

import "testing"

func TestEvaluateMetrics(t *testing.T) {
	truth := &TruthSet{
		Version: "1.0.0",
		Findings: []TruthFinding{
			{ID: "tp-1", Kind: "TP", Repo: "demo-cpp-motion-ctrl", File: "protocol/json_codec.cpp", LineStart: 8, LineEnd: 20, Task: "cjson-scan"},
			{ID: "tp-2", Kind: "TP", Repo: "demo-cpp-motion-ctrl", File: "motion/trajectory_planner.cpp", LineStart: 7, LineEnd: 12, Task: "coredump-risk"},
			{ID: "tn-1", Kind: "TN", Repo: "demo-cpp-motion-ctrl", File: "protocol/json_codec.cpp", LineStart: 50, LineEnd: 66, Task: "cjson-scan"},
			{ID: "tn-2", Kind: "TN", Repo: "demo-cpp-motion-ctrl", File: "sensor/frame_buffer.cpp", LineStart: 15, LineEnd: 26, Task: "coredump-risk"},
		},
	}

	raw := `{"issues":[
		{"repo":"demo-cpp-motion-ctrl","file_path":"/data/codes/sandbox/demo-cpp-motion-ctrl/protocol/json_codec.cpp","line_no":14,"task_name":"cjson-scan"},
		{"repo":"demo-cpp-motion-ctrl","file_path":"sensor/frame_buffer.cpp","line_no":20,"task_name":"coredump-risk"}
	]}`
	reported, err := ParseReportedIssues([]byte(raw))
	if err != nil {
		t.Fatalf("ParseReportedIssues 失败: %v", err)
	}
	rep := Evaluate(truth, reported, 5)
	if rep.MatchedTP != 1 || rep.MissedFN != 1 {
		t.Fatalf("TP/FN 计算异常: %+v", rep)
	}
	if rep.FalsePositiveOnTN != 1 || rep.SuppressedTN != 1 {
		t.Fatalf("TN 计算异常: %+v", rep)
	}
	if rep.Recall != 0.5 || rep.Precision != 0.5 || rep.FPSuppressionRate != 0.5 {
		t.Fatalf("比率指标异常: %+v", rep)
	}
}
