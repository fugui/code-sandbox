package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"code-common/backend/gormdb"
	"code-common/backend/version"
	"code-sandbox/config"
	"code-sandbox/pkg/evaluator"
	"code-sandbox/pkg/fakegit"
	"code-sandbox/pkg/scenarios"
	"code-sandbox/pkg/seeder"

	"gorm.io/gorm"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	if cmd == "-version" || cmd == "--version" || cmd == "version" {
		version.PrintCLI("code-sandbox")
		return
	}
	if cmd == "-h" || cmd == "--help" || cmd == "help" {
		printUsage()
		return
	}

	switch cmd {
	case "serve":
		runServe(args)
	case "up":
		runUp(args)
	case "down":
		runDown(args)
	case "reset":
		runReset(args)
	case "status":
		runStatus(args)
	case "list-scenarios":
		printJSON(scenarios.List())
	case "scenario":
		runScenario(args)
	case "eval":
		runEval(args)
	default:
		fmt.Fprintf(os.Stderr, "未知子命令: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func loadCfg(explicitPath string) *config.Config {
	path := strings.TrimSpace(explicitPath)
	if path == "" {
		if _, err := os.Stat("config.yaml"); err == nil {
			path = "config.yaml"
		}
	}
	cfg, err := config.Load(path)
	if err != nil {
		log.Fatalf("[code-sandbox] 加载配置失败: %v", err)
	}
	return cfg
}

func openDB(cfg *config.Config) *gorm.DB {
	db, err := gormdb.Connect(cfg.Database, gormdb.Options{
		ServiceName: "code-sandbox",
	})
	if err != nil {
		log.Fatalf("[code-sandbox] 连接共享 PostgreSQL 失败: %v", err)
	}
	return db
}

func newFakeGit(cfg *config.Config, dataDirOverride, baseURLOverride string) *fakegit.Server {
	dataDir := cfg.Server.DataDir
	if strings.TrimSpace(dataDirOverride) != "" {
		dataDir = dataDirOverride
	}
	baseURL := cfg.Server.PublicBaseURL
	if strings.TrimSpace(baseURLOverride) != "" {
		baseURL = strings.TrimRight(strings.TrimSpace(baseURLOverride), "/")
	}
	srv, err := fakegit.NewServer(fakegit.Options{
		DataDir:        dataDir,
		PublicBaseURL:  baseURL,
		WebhookTargets: cfg.Server.WebhookTargets,
	})
	if err != nil {
		log.Fatalf("[code-sandbox] 初始化 fakegit 失败: %v", err)
	}
	return srv
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	cfgPath := fs.String("config", "", "配置文件路径（默认读取 ./config.yaml 若存在）")
	listenAddr := fs.String("listen", "", "覆写监听地址（如 :9085）")
	dataDir := fs.String("data-dir", "", "覆写数据持久化目录（如 ./data）")
	publicURL := fs.String("public-url", "", "覆写对外基准地址（如 http://127.0.0.1:9085）")
	mustParse(fs, args)

	cfg := loadCfg(*cfgPath)
	if strings.TrimSpace(*listenAddr) != "" {
		cfg.Server.ListenAddr = strings.TrimSpace(*listenAddr)
	}
	srv := newFakeGit(cfg, *dataDir, *publicURL)
	if err := srv.EnsureCorpusRepos(); err != nil {
		log.Fatalf("[code-sandbox] 初始化内置靶场裸仓失败: %v", err)
	}

	version.LogStartup("code-sandbox", cfg.Server.ListenAddr)
	log.Printf("[code-sandbox] Git Smart HTTP 与 GitLab v4 API 已就绪，repos_root=%s", srv.ReposRoot())

	httpSrv := &http.Server{
		Addr:              cfg.Server.ListenAddr,
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	select {
	case sig := <-sigCh:
		log.Printf("[code-sandbox] 收到退出信号 %s，开始优雅停机...", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(ctx); err != nil {
			log.Printf("[code-sandbox] 优雅停机告警: %v", err)
		}
	case err := <-errCh:
		log.Fatalf("[code-sandbox] HTTP 服务异常退出: %v", err)
	}
}

func runUp(args []string) {
	fs := flag.NewFlagSet("up", flag.ExitOnError)
	cfgPath := fs.String("config", "", "配置文件路径")
	dataDir := fs.String("data-dir", "", "覆写数据持久化目录")
	publicURL := fs.String("public-url", "", "覆写靶场 Git 基准地址")
	skipDB := fs.Bool("skip-db", false, "仅初始化本地裸仓，跳过 PostgreSQL 播种")
	mustParse(fs, args)

	cfg := loadCfg(*cfgPath)
	srv := newFakeGit(cfg, *dataDir, *publicURL)
	if err := srv.EnsureCorpusRepos(); err != nil {
		log.Fatalf("[code-sandbox] 初始化内置靶场裸仓失败: %v", err)
	}
	res := map[string]any{
		"repos_root": srv.ReposRoot(),
		"git_base":   cfg.Server.PublicBaseURL,
	}
	if !*skipDB {
		db := openDB(cfg)
		sum, err := seeder.UpWithOptions(context.Background(), db, seeder.UpOptions{
			GitBaseURL:   effectiveURL(*publicURL, cfg.Server.PublicBaseURL),
			CommitHashes: srv.RepoHeadCommits(),
		})
		if err != nil {
			log.Fatalf("[code-sandbox] 播种共享数据库失败: %v", err)
		}
		res["db_summary"] = sum
	}
	printJSON(res)
}

func runDown(args []string) {
	fs := flag.NewFlagSet("down", flag.ExitOnError)
	cfgPath := fs.String("config", "", "配置文件路径")
	dataDir := fs.String("data-dir", "", "覆写数据持久化目录")
	removeFiles := fs.Bool("remove-files", false, "同时删除本地 data/ 裸仓与状态文件")
	skipDB := fs.Bool("skip-db", false, "跳过数据库清理")
	mustParse(fs, args)

	cfg := loadCfg(*cfgPath)
	res := map[string]any{}
	if !*skipDB {
		db := openDB(cfg)
		clean, err := seeder.Down(context.Background(), db)
		if err != nil {
			log.Fatalf("[code-sandbox] 清理数据库沙箱记录失败: %v", err)
		}
		res["db_cleaned"] = clean
	}
	if *removeFiles {
		target := cfg.Server.DataDir
		if strings.TrimSpace(*dataDir) != "" {
			target = strings.TrimSpace(*dataDir)
		}
		if err := os.RemoveAll(target); err != nil {
			log.Fatalf("[code-sandbox] 删除本地沙箱数据目录 %s 失败: %v", target, err)
		}
		res["removed_data_dir"] = target
	}
	printJSON(res)
}

func runReset(args []string) {
	fs := flag.NewFlagSet("reset", flag.ExitOnError)
	cfgPath := fs.String("config", "", "配置文件路径")
	dataDir := fs.String("data-dir", "", "覆写数据持久化目录")
	mustParse(fs, args)

	cfg := loadCfg(*cfgPath)
	srv := newFakeGit(cfg, *dataDir, "")
	if err := srv.ResetCorpusRepos(); err != nil {
		log.Fatalf("[code-sandbox] 回滚靶场仓失败: %v", err)
	}
	printJSON(map[string]any{"status": "reset_done", "repos_root": srv.ReposRoot()})
}

func runStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	cfgPath := fs.String("config", "", "配置文件路径")
	skipDB := fs.Bool("skip-db", false, "跳过数据库状态查询")
	mustParse(fs, args)

	cfg := loadCfg(*cfgPath)
	res := map[string]any{
		"listen_addr":     cfg.Server.ListenAddr,
		"public_base_url": cfg.Server.PublicBaseURL,
		"data_dir":        cfg.Server.DataDir,
	}
	if !*skipDB {
		db := openDB(cfg)
		st, err := seeder.Status(context.Background(), db)
		if err != nil {
			log.Fatalf("[code-sandbox] 查询数据库状态失败: %v", err)
		}
		res["db_status"] = st
	}
	printJSON(res)
}

func runScenario(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "错误: 请指定剧本名称，运行 code-sandbox list-scenarios 查看全部剧本")
		os.Exit(1)
	}
	name := args[0]
	fs := flag.NewFlagSet("scenario", flag.ExitOnError)
	cfgPath := fs.String("config", "", "配置文件路径")
	apiURL := fs.String("api-url", "", "GitLab v4 API 基地址（默认 <public_base_url>/api/v4）")
	token := fs.String("token", "", "PRIVATE-TOKEN（默认使用配置中的 api_token）")
	dataDir := fs.String("data-dir", "", "reset-repos 剧本使用的本地数据目录")
	mustParse(fs, args[1:])

	cfg := loadCfg(*cfgPath)
	if name == "reset-repos" {
		srv := newFakeGit(cfg, *dataDir, "")
		if err := srv.ResetCorpusRepos(); err != nil {
			log.Fatalf("[code-sandbox] 执行 reset-repos 失败: %v", err)
		}
		printJSON(map[string]any{"scenario": "reset-repos", "status": "ok"})
		return
	}
	base := strings.TrimSpace(*apiURL)
	if base == "" {
		base = cfg.Server.PublicBaseURL + "/api/v4"
	}
	tok := strings.TrimSpace(*token)
	if tok == "" {
		tok = cfg.Server.APIToken
	}
	res, err := scenarios.Run(context.Background(), name, scenarios.RunOptions{
		APIBaseURL: base,
		Token:      tok,
	})
	if err != nil {
		log.Fatalf("[code-sandbox] 剧本 %s 执行失败: %v", name, err)
	}
	printJSON(res)
}

func runEval(args []string) {
	fs := flag.NewFlagSet("eval", flag.ExitOnError)
	truthPath := fs.String("truth", filepath.Join("benchmarks", "truth.json"), "truth.json 路径")
	reportPath := fs.String("report", "", "code-shield 导出的 JSON 报告路径（必填）")
	tolerance := fs.Int("tolerance", 15, "行号漂移容差（默认 ±15 行）")
	mustParse(fs, args)

	if strings.TrimSpace(*reportPath) == "" {
		fmt.Fprintln(os.Stderr, "错误: 请通过 --report 指定待评测 JSON 报告路径")
		os.Exit(1)
	}
	truth, err := evaluator.LoadTruth(*truthPath)
	if err != nil {
		log.Fatalf("[code-sandbox] 加载真值失败: %v", err)
	}
	issues, err := evaluator.LoadReportedIssues(*reportPath)
	if err != nil {
		log.Fatalf("[code-sandbox] 加载报告失败: %v", err)
	}
	rep := evaluator.Evaluate(truth, issues, *tolerance)
	printJSON(rep)
}

func effectiveURL(override, fallback string) string {
	if strings.TrimSpace(override) != "" {
		return strings.TrimRight(strings.TrimSpace(override), "/")
	}
	return strings.TrimRight(strings.TrimSpace(fallback), "/")
}

func mustParse(fs *flag.FlagSet, args []string) {
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
}

func printJSON(v any) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Fatalf("[code-sandbox] JSON 序列化失败: %v", err)
	}
	fmt.Println(string(raw))
}

func printUsage() {
	fmt.Println(`code-sandbox - CodeBench 现网数字孪生靶场 CLI

用法:
  code-sandbox -version                                查看构建版本指纹
  code-sandbox serve [--config ...] [--listen :9085]   启动本地真 Git Smart HTTP + GitLab v4 + Mock 接收服务
  code-sandbox up [--skip-db] [--public-url ...]       幂等初始化 4 个内置靶场裸仓并播种共享数据库
  code-sandbox down [--remove-files] [--skip-db]       安全清理沙箱数据库记录（可选删除本地 data/）
  code-sandbox reset [--data-dir ...]                  将全部内置靶场仓回滚至 sandbox-v1 基线
  code-sandbox status [--skip-db]                      查看当前沙箱配置与数据库状态
  code-sandbox list-scenarios                          列出全部动态演进剧本
  code-sandbox scenario <name> [--api-url ...]         执行指定动态演进剧本
  code-sandbox eval --report <path> [--truth ...]      对比 code-shield JSON 报告与 truth.json 计算精度指标`)
}
