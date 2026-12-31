package fakegit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cgi"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"code-common/backend/version"
	"code-sandbox/corpus"
)

const maxBodyBytes = 16 << 20

// Options 配置本地仿真 Git / GitLab v4 / 外部回调接收服务。
type Options struct {
	DataDir        string
	PublicBaseURL  string
	WebhookTargets []string
	HTTPClient     *http.Client
}

// Server 同时提供真实 Git Smart HTTP、GitLab v4 / v1 兼容 API 与 /_mock/* 外部回调接收器。
type Server struct {
	dataDir        string
	reposRoot      string
	publicBaseURL  string
	webhookTargets []string
	gitHTTPBackend string
	httpClient     *http.Client
	store          *store
}

// NewServer 初始化 fakegit 服务实例并定位本机 git-http-backend。
func NewServer(opts Options) (*Server, error) {
	if strings.TrimSpace(opts.DataDir) == "" {
		return nil, fmt.Errorf("dataDir 不能为空")
	}
	absData, err := filepath.Abs(opts.DataDir)
	if err != nil {
		return nil, err
	}
	reposRoot := filepath.Join(absData, "repos")
	if err := os.MkdirAll(reposRoot, 0o755); err != nil {
		return nil, fmt.Errorf("创建 repos 目录失败: %w", err)
	}
	execPathBytes, err := exec.Command("git", "--exec-path").Output()
	if err != nil {
		return nil, fmt.Errorf("执行 git --exec-path 失败: %w", err)
	}
	backendPath := filepath.Join(strings.TrimSpace(string(execPathBytes)), "git-http-backend")
	if _, statErr := os.Stat(backendPath); statErr != nil {
		return nil, fmt.Errorf("未找到 git-http-backend (%s): %w", backendPath, statErr)
	}
	st, err := newStore(absData)
	if err != nil {
		return nil, err
	}
	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	baseURL := strings.TrimRight(strings.TrimSpace(opts.PublicBaseURL), "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:9085"
	}
	return &Server{
		dataDir:        absData,
		reposRoot:      reposRoot,
		publicBaseURL:  baseURL,
		webhookTargets: append([]string(nil), opts.WebhookTargets...),
		gitHTTPBackend: backendPath,
		httpClient:     client,
		store:          st,
	}, nil
}

// ReposRoot 返回裸仓存储根目录。
func (s *Server) ReposRoot() string {
	return s.reposRoot
}

// RepoHeadCommits 返回各内置靶场裸仓当前 main 分支 HEAD 40 位提交哈希。
func (s *Server) RepoHeadCommits() map[string]string {
	out := make(map[string]string)
	for _, spec := range corpus.Repos() {
		bareDir := s.bareRepoPath(spec.Namespace, spec.Name)
		sha, err := runGit(bareDir, "rev-parse", "refs/heads/main")
		if err == nil && sha != "" {
			out[spec.Name] = sha
		}
	}
	return out
}

func defaultSandboxMembers() []*Member {
	return []*Member{
		{ID: 1, Username: "sandbox-bot", Name: "沙箱机器人", AccessLevel: 50},
		{ID: 2, Username: "chenxinghe", Name: "陈星河", AccessLevel: 40},
		{ID: 3, Username: "wangsiyuan", Name: "王思源", AccessLevel: 30},
		{ID: 4, Username: "suqinglan", Name: "苏清澜", AccessLevel: 40},
		{ID: 5, Username: "zhaozimo", Name: "赵子墨", AccessLevel: 30},
		{ID: 6, Username: "lujingxing", Name: "陆景行", AccessLevel: 40},
		{ID: 7, Username: "sunruoxi", Name: "孙若曦", AccessLevel: 30},
		{ID: 8, Username: "shenmobai", Name: "沈墨白", AccessLevel: 40},
		{ID: 9, Username: "wumingzhe", Name: "吴明哲", AccessLevel: 30},
		{ID: 10, Username: "guchangan", Name: "顾长安", AccessLevel: 40},
		{ID: 11, Username: "xieyunshu", Name: "谢云舒", AccessLevel: 40},
		{ID: 12, Username: "songqinghuan", Name: "宋清欢", AccessLevel: 40},
		{ID: 13, Username: "hemingze", Name: "何明泽", AccessLevel: 30},
		{ID: 14, Username: "linqingya", Name: "林清雅", AccessLevel: 30},
		{ID: 15, Username: "gaoyuchen", Name: "高宇晨", AccessLevel: 40},
	}
}

// EnsureCorpusRepos 幂等初始化 sandbox 群组与 4 个内置靶场裸仓（打上 sandbox-v1 标签）。
func (s *Server) EnsureCorpusRepos() error {
	s.store.mu.Lock()
	var sandboxGroup *Group
	for _, g := range s.store.data.Groups {
		if g.FullPath == "sandbox" {
			sandboxGroup = g
			break
		}
	}
	if sandboxGroup == nil {
		sandboxGroup = &Group{
			ID:       100,
			Name:     "sandbox",
			Path:     "sandbox",
			FullPath: "sandbox",
		}
		s.store.data.Groups = append(s.store.data.Groups, sandboxGroup)
	}
	s.store.mu.Unlock()

	for _, spec := range corpus.Repos() {
		bareDir := s.bareRepoPath(spec.Namespace, spec.Name)
		alreadyInit := false
		if _, err := os.Stat(filepath.Join(bareDir, "HEAD")); err == nil {
			alreadyInit = true
		}
		if !alreadyInit {
			if err := initBareRepo(bareDir); err != nil {
				return fmt.Errorf("初始化裸仓 %s 失败: %w", spec.Name, err)
			}
			files, err := corpus.ReadRepoFiles(spec.Name)
			if err != nil {
				return fmt.Errorf("读取嵌入靶场 %s 失败: %w", spec.Name, err)
			}
			if err := seedBareRepoFiles(bareDir, files, "main", "chore(sandbox): initial "+spec.Name+" (sandbox-v1)", "sandbox-v1"); err != nil {
				return fmt.Errorf("播种裸仓 %s 失败: %w", spec.Name, err)
			}
			if spec.NonCompliantBranchDemo {
				if err := seedNonCompliantBranches(bareDir); err != nil {
					return fmt.Errorf("初始化 %s 陈旧分支失败: %w", spec.Name, err)
				}
			}
		}

		s.store.mu.Lock()
		exists := false
		fullPath := spec.Namespace + "/" + spec.Name
		for _, p := range s.store.data.Projects {
			if p.PathWithNamespace == fullPath || p.ID == spec.ProjectID {
				exists = true
				break
			}
		}
		if !exists {
			s.store.data.Projects = append(s.store.data.Projects, &Project{
				ID:                spec.ProjectID,
				Name:              spec.Name,
				Path:              spec.Name,
				PathWithNamespace: fullPath,
				NamespaceID:       sandboxGroup.ID,
				DefaultBranch:     "main",
				Description:       spec.Description,
				Visibility:        "private",
				MainLanguage:      spec.DefaultLang,
				CreatedAt:         time.Now(),
			})
			// 对合规演示仓（非 demo-go-trade-gateway）默认保护 main；demo-go-trade-gateway 故意留空保护规则便于合规巡检发现
			if !spec.NonCompliantBranchDemo {
				s.store.data.ProtectedBranches[spec.ProjectID] = []*ProtectedBranch{
					{
						ID:                s.store.data.NextProtectID,
						Name:              "main",
						PushAccessLevel:   40,
						MergeAccessLevel:  40,
						DevelopersCanPush: false,
					},
				}
				s.store.data.NextProtectID++
			}
			s.store.data.Members[spec.ProjectID] = defaultSandboxMembers()
		}
		if err := s.store.saveLocked(); err != nil {
			s.store.mu.Unlock()
			return err
		}
		s.store.mu.Unlock()
	}
	return nil
}

// ResetCorpusRepos 将 4 个内置靶场仓强制回滚至 sandbox-v1 标签并关闭测试过程中开启的 MR。
func (s *Server) ResetCorpusRepos() error {
	for _, spec := range corpus.Repos() {
		bareDir := s.bareRepoPath(spec.Namespace, spec.Name)
		if _, err := os.Stat(filepath.Join(bareDir, "HEAD")); err != nil {
			continue
		}
		if err := resetRepoToTag(bareDir, "main", "sandbox-v1"); err != nil {
			return fmt.Errorf("回滚仓库 %s 失败: %w", spec.Name, err)
		}
		// 清理非基线分支，并恢复非合规演示仓的陈旧分支
		branches, err := listBranches(bareDir, "main", map[string]bool{})
		if err == nil {
			for _, b := range branches {
				if b.Name == "main" {
					continue
				}
				if spec.NonCompliantBranchDemo && (b.Name == "feature/legacy-promo" || b.Name == "wip/abandoned-refund") {
					continue
				}
				if delErr := deleteBranch(bareDir, b.Name); delErr != nil {
					log.Printf("[fakegit] 清理测试分支 %s/%s 失败: %v", spec.Name, b.Name, delErr)
				}
			}
		}
		if spec.NonCompliantBranchDemo {
			if err := seedNonCompliantBranches(bareDir); err != nil {
				return fmt.Errorf("恢复 %s 陈旧分支失败: %w", spec.Name, err)
			}
		}
	}

	s.store.mu.Lock()
	for pid, list := range s.store.data.MergeRequests {
		for _, mr := range list {
			if mr.State == "opened" {
				mr.State = "closed"
				mr.UpdatedAt = time.Now()
			}
		}
		s.store.data.MergeRequests[pid] = list
	}
	err := s.store.saveLocked()
	s.store.mu.Unlock()
	return err
}

// ServeHTTP 实现 http.Handler。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	escapedPath := r.URL.EscapedPath()
	if escapedPath == "" {
		escapedPath = "/"
	}

	switch {
	case r.Method == http.MethodGet && (r.URL.Path == "/api/health" || r.URL.Path == "/health"):
		writeJSON(w, http.StatusOK, map[string]any{
			"status":     "ok",
			"service":    "code-sandbox",
			"repos_root": s.reposRoot,
		})
		return
	case r.Method == http.MethodGet && r.URL.Path == "/api/version":
		info := version.Get()
		writeJSON(w, http.StatusOK, map[string]string{
			"service":      "code-sandbox",
			"version":      info.Version,
			"commit_id":    info.CommitID,
			"build_time":   info.BuildTime,
			"full_version": info.Full,
		})
		return
	case strings.HasPrefix(r.URL.Path, "/_mock/"):
		s.handleMock(w, r)
		return
	case strings.HasPrefix(escapedPath, "/api/v4/") || strings.HasPrefix(escapedPath, "/api/v1/"):
		s.handleAPI(w, r, escapedPath)
		return
	case strings.Contains(escapedPath, ".git/"):
		s.handleGitSmartHTTP(w, r)
		return
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "not found"})
	}
}

func (s *Server) handleGitSmartHTTP(w http.ResponseWriter, r *http.Request) {
	handler := &cgi.Handler{
		Path: s.gitHTTPBackend,
		Dir:  s.reposRoot,
		Env: []string{
			"GIT_PROJECT_ROOT=" + s.reposRoot,
			"GIT_HTTP_EXPORT_ALL=1",
			"PATH_INFO=" + r.URL.Path,
			"REMOTE_USER=sandbox-bot",
		},
	}
	handler.ServeHTTP(w, r)
}

func (s *Server) handleMock(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/_mock/events" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"events": s.store.listMockEvents()})
	case r.URL.Path == "/_mock/events" && r.Method == http.MethodDelete:
		s.store.clearMockEvents()
		writeJSON(w, http.StatusOK, map[string]any{"status": "cleared"})
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/_mock/notify/"):
		body := readBodyString(r)
		evt := s.store.recordMockEvent("notify", r.URL.Path, body)
		writeJSON(w, http.StatusOK, map[string]any{"status": "accepted", "event_id": evt.ID})
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/_mock/ci/"):
		body := readBodyString(r)
		evt := s.store.recordMockEvent("ci", r.URL.Path, body)
		writeJSON(w, http.StatusOK, map[string]any{"status": "accepted", "event_id": evt.ID})
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "mock endpoint not found"})
	}
}

func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request, escapedPath string) {
	rel := stripAPIPrefix(escapedPath)
	segs := splitNonEmpty(rel)
	if len(segs) == 0 {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}

	switch {
	case r.Method == http.MethodGet && len(segs) == 1 && segs[0] == "groups":
		s.handleListGroups(w)
	case r.Method == http.MethodGet && len(segs) == 3 && segs[0] == "groups" && segs[2] == "subgroups":
		writeJSON(w, http.StatusOK, []any{})
	case r.Method == http.MethodGet && len(segs) == 3 && segs[0] == "groups" && segs[2] == "projects":
		s.handleListGroupProjects(w, segs[1])
	case r.Method == http.MethodGet && len(segs) == 1 && segs[0] == "users":
		writeJSON(w, http.StatusOK, defaultSandboxMembers())
	case r.Method == http.MethodGet && len(segs) == 1 && segs[0] == "projects":
		s.handleListProjects(w)
	case r.Method == http.MethodPost && len(segs) == 1 && segs[0] == "projects":
		s.handleCreateProject(w, r)
	case r.Method == http.MethodGet && len(segs) == 2 && segs[0] == "projects":
		s.handleGetProject(w, segs[1])
	case r.Method == http.MethodPut && len(segs) == 2 && segs[0] == "projects":
		s.handleUpdateProject(w, r, segs[1])
	case r.Method == http.MethodGet && len(segs) == 4 && segs[0] == "projects" && segs[2] == "repository" && segs[3] == "branches":
		s.handleListBranches(w, segs[1])
	case r.Method == http.MethodPost && len(segs) == 4 && segs[0] == "projects" && segs[2] == "repository" && segs[3] == "branches":
		s.handleCreateBranch(w, r, segs[1])
	case r.Method == http.MethodPost && len(segs) == 3 && segs[0] == "projects" && segs[2] == "branches":
		s.handleCreateBranch(w, r, segs[1])
	case r.Method == http.MethodDelete && len(segs) == 5 && segs[0] == "projects" && segs[2] == "repository" && segs[3] == "branches":
		s.handleDeleteBranch(w, segs[1], segs[4])
	case r.Method == http.MethodPost && len(segs) == 4 && segs[0] == "projects" && segs[2] == "repository" && segs[3] == "commits":
		s.handleCommitFiles(w, r, segs[1])
	case r.Method == http.MethodGet && len(segs) == 3 && segs[0] == "projects" && segs[2] == "protected_branches":
		s.handleListProtectedBranches(w, segs[1])
	case r.Method == http.MethodPost && len(segs) == 3 && segs[0] == "projects" && segs[2] == "protected_branches":
		s.handleProtectBranch(w, r, segs[1])
	case r.Method == http.MethodDelete && len(segs) == 4 && segs[0] == "projects" && segs[2] == "protected_branches":
		s.handleUnprotectBranch(w, segs[1], segs[3])
	case r.Method == http.MethodGet && len(segs) == 3 && segs[0] == "projects" && segs[2] == "merge_requests":
		s.handleListMRs(w, r, segs[1])
	case r.Method == http.MethodPost && len(segs) == 3 && segs[0] == "projects" && segs[2] == "merge_requests":
		s.handleCreateMR(w, r, segs[1])
	case r.Method == http.MethodPut && len(segs) == 4 && segs[0] == "projects" && segs[2] == "merge_requests":
		s.handleUpdateMR(w, r, segs[1], segs[3])
	case r.Method == http.MethodPut && len(segs) == 5 && segs[0] == "projects" && segs[2] == "merge_requests" && segs[4] == "merge":
		s.handleMergeMR(w, segs[1], segs[3])
	case r.Method == http.MethodGet && len(segs) == 5 && segs[0] == "projects" && segs[2] == "merge_requests" && segs[4] == "changes":
		s.handleMRChanges(w, segs[1], segs[3])
	case r.Method == http.MethodGet && len(segs) == 5 && segs[0] == "projects" && segs[2] == "merge_requests" && segs[4] == "notes":
		s.handleListMRNotes(w, segs[1], segs[3])
	case r.Method == http.MethodPost && len(segs) == 5 && segs[0] == "projects" && segs[2] == "merge_requests" && segs[4] == "notes":
		s.handleCreateMRNote(w, r, segs[1], segs[3])
	case r.Method == http.MethodGet && segs[0] == "projects" && ((len(segs) == 3 && segs[2] == "members") || (len(segs) == 4 && segs[2] == "members" && segs[3] == "all")):
		s.handleListMembers(w, segs[1])
	case r.Method == http.MethodPost && len(segs) == 3 && segs[0] == "projects" && segs[2] == "members":
		s.handleAddMember(w, r, segs[1])
	case r.Method == http.MethodGet && len(segs) == 3 && segs[0] == "projects" && segs[2] == "hooks":
		s.handleListHooks(w, segs[1])
	case r.Method == http.MethodPost && len(segs) == 3 && segs[0] == "projects" && segs[2] == "hooks":
		s.handleCreateHook(w, r, segs[1])
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"message": fmt.Sprintf("unsupported endpoint: %s %s", r.Method, rel)})
	}
}

func (s *Server) projectView(p *Project) map[string]any {
	httpURL := fmt.Sprintf("%s/%s.git", s.publicBaseURL, p.PathWithNamespace)
	webURL := fmt.Sprintf("%s/%s", s.publicBaseURL, p.PathWithNamespace)
	return map[string]any{
		"id":                       p.ID,
		"name":                     p.Name,
		"path":                     p.Path,
		"path_with_namespace":      p.PathWithNamespace,
		"namespace_id":             p.NamespaceID,
		"default_branch":           p.DefaultBranch,
		"description":              p.Description,
		"visibility":               p.Visibility,
		"http_url_to_repo":         httpURL,
		"ssh_url_to_repo":          httpURL,
		"web_url":                  webURL,
		"main_repository_language": p.MainLanguage,
		"created_at":               p.CreatedAt,
	}
}

func (s *Server) findProject(key string) (*Project, bool) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	decoded, err := url.PathUnescape(key)
	if err != nil {
		decoded = key
	}
	decoded = strings.TrimSpace(decoded)
	if id, convErr := strconv.ParseInt(decoded, 10, 64); convErr == nil {
		for _, p := range s.store.data.Projects {
			if p.ID == id {
				cp := *p
				return &cp, true
			}
		}
	}
	for _, p := range s.store.data.Projects {
		if p.PathWithNamespace == decoded || p.Name == decoded {
			cp := *p
			return &cp, true
		}
	}
	return nil, false
}

func (s *Server) bareRepoPath(namespace, name string) string {
	return filepath.Join(s.reposRoot, namespace, name+".git")
}

func (s *Server) bareRepoForProject(p *Project) string {
	return filepath.Join(s.reposRoot, filepath.FromSlash(p.PathWithNamespace)+".git")
}

func (s *Server) handleListGroups(w http.ResponseWriter) {
	s.store.mu.RLock()
	out := make([]*Group, len(s.store.data.Groups))
	copy(out, s.store.data.Groups)
	s.store.mu.RUnlock()
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleListGroupProjects(w http.ResponseWriter, groupKey string) {
	decoded, err := url.PathUnescape(groupKey)
	if err != nil {
		decoded = groupKey
	}
	gid, _ := strconv.ParseInt(decoded, 10, 64)
	s.store.mu.RLock()
	var out []map[string]any
	for _, p := range s.store.data.Projects {
		if (gid > 0 && p.NamespaceID == gid) || strings.HasPrefix(p.PathWithNamespace, decoded+"/") {
			out = append(out, s.projectView(p))
		}
	}
	s.store.mu.RUnlock()
	if out == nil {
		out = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleListProjects(w http.ResponseWriter) {
	s.store.mu.RLock()
	out := make([]map[string]any, 0, len(s.store.data.Projects))
	for _, p := range s.store.data.Projects {
		out = append(out, s.projectView(p))
	}
	s.store.mu.RUnlock()
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetProject(w http.ResponseWriter, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	writeJSON(w, http.StatusOK, s.projectView(p))
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name                 string `json:"name"`
		Path                 string `json:"path"`
		NamespaceID          int64  `json:"namespace_id"`
		Description          string `json:"description"`
		Visibility           string `json:"visibility"`
		DefaultBranch        string `json:"default_branch"`
		InitializeWithReadme bool   `json:"initialize_with_readme"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "name is required"})
		return
	}
	repoPath := strings.TrimSpace(req.Path)
	if repoPath == "" {
		repoPath = name
	}
	defBranch := strings.TrimSpace(req.DefaultBranch)
	if defBranch == "" {
		defBranch = "main"
	}
	vis := strings.TrimSpace(req.Visibility)
	if vis == "" {
		vis = "private"
	}

	s.store.mu.Lock()
	nsPath := "sandbox"
	nsID := req.NamespaceID
	for _, g := range s.store.data.Groups {
		if g.ID == nsID {
			nsPath = g.FullPath
			break
		}
	}
	if nsID <= 0 {
		nsID = 100
	}
	fullPath := nsPath + "/" + repoPath
	for _, existing := range s.store.data.Projects {
		if existing.PathWithNamespace == fullPath {
			s.store.mu.Unlock()
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "project already exists"})
			return
		}
	}
	pid := s.store.data.NextProjectID
	s.store.data.NextProjectID++
	proj := &Project{
		ID:                pid,
		Name:              name,
		Path:              repoPath,
		PathWithNamespace: fullPath,
		NamespaceID:       nsID,
		DefaultBranch:     defBranch,
		Description:       req.Description,
		Visibility:        vis,
		CreatedAt:         time.Now(),
	}
	bareDir := s.bareRepoForProject(proj)
	if err := initBareRepo(bareDir); err != nil {
		s.store.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	if req.InitializeWithReadme {
		if err := seedBareRepoFiles(bareDir, map[string][]byte{"README.md": []byte("# " + name + "\n")}, defBranch, "chore: initialize repository", ""); err != nil {
			s.store.mu.Unlock()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
			return
		}
	}
	s.store.data.Projects = append(s.store.data.Projects, proj)
	if err := s.store.saveLocked(); err != nil {
		s.store.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	view := s.projectView(proj)
	s.store.mu.Unlock()
	writeJSON(w, http.StatusCreated, view)
}

func (s *Server) handleUpdateProject(w http.ResponseWriter, r *http.Request, projectKey string) {
	var body map[string]any
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	var target *Project
	decoded, _ := url.PathUnescape(projectKey)
	if id, err := strconv.ParseInt(decoded, 10, 64); err == nil {
		for _, p := range s.store.data.Projects {
			if p.ID == id {
				target = p
				break
			}
		}
	} else {
		for _, p := range s.store.data.Projects {
			if p.PathWithNamespace == decoded || p.Name == decoded {
				target = p
				break
			}
		}
	}
	if target == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	if desc, ok := body["description"].(string); ok {
		target.Description = desc
	}
	if vis, ok := body["visibility"].(string); ok && vis != "" {
		target.Visibility = vis
	}
	if err := s.store.saveLocked(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.projectView(target))
}

func (s *Server) handleListBranches(w http.ResponseWriter, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	s.store.mu.RLock()
	protSet := make(map[string]bool)
	for _, pb := range s.store.data.ProtectedBranches[p.ID] {
		protSet[pb.Name] = true
	}
	s.store.mu.RUnlock()

	branches, err := listBranches(s.bareRepoForProject(p), p.DefaultBranch, protSet)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, branches)
}

func (s *Server) handleCreateBranch(w http.ResponseWriter, r *http.Request, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	branch := strings.TrimSpace(r.URL.Query().Get("branch"))
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	if branch == "" {
		var body struct {
			Branch     string `json:"branch"`
			BranchName string `json:"branch_name"`
			Ref        string `json:"ref"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
			return
		}
		branch = strings.TrimSpace(body.Branch)
		if branch == "" {
			branch = strings.TrimSpace(body.BranchName)
		}
		if ref == "" {
			ref = strings.TrimSpace(body.Ref)
		}
	}
	if branch == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "branch is required"})
		return
	}
	if ref == "" {
		ref = p.DefaultBranch
	}
	bareDir := s.bareRepoForProject(p)
	if branchExists(bareDir, branch) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Branch already exists"})
		return
	}
	if err := createBranch(bareDir, branch, ref); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	sha, err := runGit(bareDir, "rev-parse", "refs/heads/"+branch)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"name":   branch,
		"commit": map[string]string{"id": sha},
	})
}

func (s *Server) handleDeleteBranch(w http.ResponseWriter, projectKey, branchKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	branch, err := url.PathUnescape(branchKey)
	if err != nil {
		branch = branchKey
	}
	if err := deleteBranch(s.bareRepoForProject(p), branch); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCommitFiles(w http.ResponseWriter, r *http.Request, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	var req struct {
		Branch        string         `json:"branch"`
		StartBranch   string         `json:"start_branch"`
		CommitMessage string         `json:"commit_message"`
		Actions       []CommitAction `json:"actions"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	if strings.TrimSpace(req.Branch) == "" || len(req.Actions) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "branch and actions are required"})
		return
	}
	msg := strings.TrimSpace(req.CommitMessage)
	if msg == "" {
		msg = "chore: update files"
	}
	head, err := commitFilesToBare(s.bareRepoForProject(p), strings.TrimSpace(req.Branch), strings.TrimSpace(req.StartBranch), msg, req.Actions)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"id":       head.ID,
		"short_id": head.ShortID,
		"message":  head.Message,
		"web_url":  fmt.Sprintf("%s/%s/-/commit/%s", s.publicBaseURL, p.PathWithNamespace, head.ID),
	})
}

func (s *Server) handleListProtectedBranches(w http.ResponseWriter, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	s.store.mu.RLock()
	list := s.store.data.ProtectedBranches[p.ID]
	if list == nil {
		list = []*ProtectedBranch{}
	}
	s.store.mu.RUnlock()
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleProtectBranch(w http.ResponseWriter, r *http.Request, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	var req struct {
		Name             string `json:"name"`
		PushAccessLevel  int    `json:"push_access_level"`
		MergeAccessLevel int    `json:"merge_access_level"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "name is required"})
		return
	}
	if req.PushAccessLevel == 0 {
		req.PushAccessLevel = 40
	}
	if req.MergeAccessLevel == 0 {
		req.MergeAccessLevel = 40
	}
	s.store.mu.Lock()
	pb := &ProtectedBranch{
		ID:                s.store.data.NextProtectID,
		Name:              name,
		PushAccessLevel:   req.PushAccessLevel,
		MergeAccessLevel:  req.MergeAccessLevel,
		DevelopersCanPush: req.PushAccessLevel <= 30,
	}
	s.store.data.NextProtectID++
	s.store.data.ProtectedBranches[p.ID] = append(s.store.data.ProtectedBranches[p.ID], pb)
	if err := s.store.saveLocked(); err != nil {
		s.store.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Unlock()
	writeJSON(w, http.StatusCreated, pb)
}

func (s *Server) handleUnprotectBranch(w http.ResponseWriter, projectKey, branchKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	name, err := url.PathUnescape(branchKey)
	if err != nil {
		name = branchKey
	}
	s.store.mu.Lock()
	list := s.store.data.ProtectedBranches[p.ID]
	filtered := make([]*ProtectedBranch, 0, len(list))
	for _, pb := range list {
		if pb.Name != name {
			filtered = append(filtered, pb)
		}
	}
	s.store.data.ProtectedBranches[p.ID] = filtered
	if err := s.store.saveLocked(); err != nil {
		s.store.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListMRs(w http.ResponseWriter, r *http.Request, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	src := strings.TrimSpace(r.URL.Query().Get("source_branch"))
	tgt := strings.TrimSpace(r.URL.Query().Get("target_branch"))

	s.store.mu.RLock()
	var out []*MergeRequest
	for _, mr := range s.store.data.MergeRequests[p.ID] {
		if state != "" && state != "all" && mr.State != state {
			continue
		}
		if src != "" && mr.SourceBranch != src {
			continue
		}
		if tgt != "" && mr.TargetBranch != tgt {
			continue
		}
		out = append(out, mr)
	}
	s.store.mu.RUnlock()
	if out == nil {
		out = []*MergeRequest{}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateMR(w http.ResponseWriter, r *http.Request, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	var req struct {
		SourceBranch       string `json:"source_branch"`
		TargetBranch       string `json:"target_branch"`
		Title              string `json:"title"`
		Description        string `json:"description"`
		RemoveSourceBranch bool   `json:"remove_source_branch"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	src := strings.TrimSpace(req.SourceBranch)
	tgt := strings.TrimSpace(req.TargetBranch)
	if src == "" || tgt == "" || strings.TrimSpace(req.Title) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "source_branch, target_branch and title are required"})
		return
	}
	s.store.mu.Lock()
	list := s.store.data.MergeRequests[p.ID]
	var maxIID int64
	for _, m := range list {
		if m.IID > maxIID {
			maxIID = m.IID
		}
	}
	now := time.Now()
	mr := &MergeRequest{
		ID:                 s.store.data.NextMRID,
		IID:                maxIID + 1,
		ProjectID:          p.ID,
		Title:              req.Title,
		Description:        req.Description,
		State:              "opened",
		SourceBranch:       src,
		TargetBranch:       tgt,
		RemoveSourceBranch: req.RemoveSourceBranch,
		Author:             UserBrief{ID: 1, Username: "sandbox-bot", Name: "Sandbox Bot"},
		WebURL:             fmt.Sprintf("%s/%s/-/merge_requests/%d", s.publicBaseURL, p.PathWithNamespace, maxIID+1),
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	s.store.data.NextMRID++
	s.store.data.MergeRequests[p.ID] = append(list, mr)
	if err := s.store.saveLocked(); err != nil {
		s.store.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Unlock()

	if len(s.webhookTargets) > 0 {
		go s.dispatchMRWebhook(p, mr)
	}
	writeJSON(w, http.StatusCreated, mr)
}

func (s *Server) dispatchMRWebhook(p *Project, mr *MergeRequest) {
	changes, err := diffChanges(s.bareRepoForProject(p), mr.TargetBranch, mr.SourceBranch)
	if err != nil {
		log.Printf("[fakegit] 计算 MR diff 失败 (%s#%d): %v", p.PathWithNamespace, mr.IID, err)
	}
	codeChanges := make([]map[string]string, 0, len(changes))
	for _, ch := range changes {
		codeChanges = append(codeChanges, map[string]string{"old_path": ch.OldPath, "new_path": ch.NewPath})
	}
	httpURL := fmt.Sprintf("%s/%s.git", s.publicBaseURL, p.PathWithNamespace)
	payload := map[string]any{
		"object_kind": "merge_request",
		"project": map[string]any{
			"name":         p.Name,
			"git_http_url": httpURL,
			"http_url":     httpURL,
		},
		"repository": map[string]any{
			"name":     p.Name,
			"homepage": fmt.Sprintf("%s/%s", s.publicBaseURL, p.PathWithNamespace),
		},
		"user": map[string]any{
			"name":     mr.Author.Name,
			"username": mr.Author.Username,
		},
		"object_attributes": map[string]any{
			"id":            mr.ID,
			"iid":           mr.IID,
			"title":         mr.Title,
			"source_branch": mr.SourceBranch,
			"target_branch": mr.TargetBranch,
			"action":        "open",
			"url":           mr.WebURL,
			"code_changes":  codeChanges,
		},
		"code_changes": codeChanges,
	}
	raw, marshalErr := json.Marshal(payload)
	if marshalErr != nil {
		log.Printf("[fakegit] 序列化 MR Webhook 失败: %v", marshalErr)
		return
	}
	for _, target := range s.webhookTargets {
		req, reqErr := http.NewRequest(http.MethodPost, target, bytes.NewReader(raw))
		if reqErr != nil {
			log.Printf("[fakegit] 构造 Webhook 请求失败 (%s): %v", target, reqErr)
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Event", "Merge Request Hook")
		resp, doErr := s.httpClient.Do(req)
		if doErr != nil {
			log.Printf("[fakegit] 推送 Webhook 失败 (%s): %v", target, doErr)
			continue
		}
		if closeErr := resp.Body.Close(); closeErr != nil {
			log.Printf("[fakegit] 关闭 Webhook 响应体失败 (%s): %v", target, closeErr)
		}
	}
}

func (s *Server) handleUpdateMR(w http.ResponseWriter, r *http.Request, projectKey, iidStr string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	iid, err := strconv.ParseInt(iidStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid mr iid"})
		return
	}
	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		StateEvent  string  `json:"state_event"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	for _, mr := range s.store.data.MergeRequests[p.ID] {
		if mr.IID != iid {
			continue
		}
		if req.Title != nil {
			mr.Title = *req.Title
		}
		if req.Description != nil {
			mr.Description = *req.Description
		}
		switch req.StateEvent {
		case "close":
			mr.State = "closed"
		case "reopen":
			mr.State = "opened"
		}
		mr.UpdatedAt = time.Now()
		if err := s.store.saveLocked(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, mr)
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Merge Request Not Found"})
}

func (s *Server) handleMergeMR(w http.ResponseWriter, projectKey, iidStr string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	iid, err := strconv.ParseInt(iidStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid mr iid"})
		return
	}
	s.store.mu.Lock()
	var target *MergeRequest
	for _, mr := range s.store.data.MergeRequests[p.ID] {
		if mr.IID == iid {
			target = mr
			break
		}
	}
	if target == nil {
		s.store.mu.Unlock()
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Merge Request Not Found"})
		return
	}
	src, tgt, title := target.SourceBranch, target.TargetBranch, target.Title
	s.store.mu.Unlock()

	if err := mergeBranches(s.bareRepoForProject(p), src, tgt, fmt.Sprintf("Merge branch '%s' into '%s': %s", src, tgt, title)); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"message": err.Error()})
		return
	}

	s.store.mu.Lock()
	target.State = "merged"
	target.UpdatedAt = time.Now()
	if err := s.store.saveLocked(); err != nil {
		s.store.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Unlock()
	writeJSON(w, http.StatusOK, target)
}

func (s *Server) handleMRChanges(w http.ResponseWriter, projectKey, iidStr string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	iid, err := strconv.ParseInt(iidStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid mr iid"})
		return
	}
	s.store.mu.RLock()
	var target *MergeRequest
	for _, mr := range s.store.data.MergeRequests[p.ID] {
		if mr.IID == iid {
			cp := *mr
			target = &cp
			break
		}
	}
	s.store.mu.RUnlock()
	if target == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Merge Request Not Found"})
		return
	}
	changes, err := diffChanges(s.bareRepoForProject(p), target.TargetBranch, target.SourceBranch)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":            target.ID,
		"iid":           target.IID,
		"title":         target.Title,
		"state":         target.State,
		"source_branch": target.SourceBranch,
		"target_branch": target.TargetBranch,
		"web_url":       target.WebURL,
		"author":        target.Author,
		"changes":       changes,
	})
}

func (s *Server) handleListMRNotes(w http.ResponseWriter, projectKey, iidStr string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	iid, err := strconv.ParseInt(iidStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid mr iid"})
		return
	}
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	for _, mr := range s.store.data.MergeRequests[p.ID] {
		if mr.IID == iid {
			notes := mr.Notes
			if notes == nil {
				notes = []MRNote{}
			}
			writeJSON(w, http.StatusOK, notes)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Merge Request Not Found"})
}

func (s *Server) handleCreateMRNote(w http.ResponseWriter, r *http.Request, projectKey, iidStr string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	iid, err := strconv.ParseInt(iidStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid mr iid"})
		return
	}
	var req struct {
		Body string `json:"body"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	for _, mr := range s.store.data.MergeRequests[p.ID] {
		if mr.IID != iid {
			continue
		}
		note := MRNote{
			ID:        s.store.data.NextNoteID,
			Body:      req.Body,
			Author:    UserBrief{ID: 1, Username: "sandbox-bot", Name: "Sandbox Bot"},
			CreatedAt: time.Now(),
		}
		s.store.data.NextNoteID++
		mr.Notes = append(mr.Notes, note)
		if err := s.store.saveLocked(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, note)
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Merge Request Not Found"})
}

func (s *Server) handleListMembers(w http.ResponseWriter, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	s.store.mu.RLock()
	list := s.store.data.Members[p.ID]
	if list == nil {
		list = []*Member{}
	}
	s.store.mu.RUnlock()
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleAddMember(w http.ResponseWriter, r *http.Request, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	var req struct {
		UserID      int64  `json:"user_id"`
		Username    string `json:"username"`
		AccessLevel int    `json:"access_level"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	if req.AccessLevel <= 0 {
		req.AccessLevel = 30
	}
	uname := strings.TrimSpace(req.Username)
	if uname == "" {
		uname = fmt.Sprintf("user-%d", req.UserID)
	}
	member := &Member{ID: req.UserID, Username: uname, Name: uname, AccessLevel: req.AccessLevel}
	s.store.mu.Lock()
	s.store.data.Members[p.ID] = append(s.store.data.Members[p.ID], member)
	if err := s.store.saveLocked(); err != nil {
		s.store.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Unlock()
	writeJSON(w, http.StatusCreated, member)
}

func (s *Server) handleListHooks(w http.ResponseWriter, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	s.store.mu.RLock()
	list := s.store.data.Hooks[p.ID]
	if list == nil {
		list = []*Hook{}
	}
	s.store.mu.RUnlock()
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateHook(w http.ResponseWriter, r *http.Request, projectKey string) {
	p, ok := s.findProject(projectKey)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "404 Project Not Found"})
		return
	}
	var req Hook
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Lock()
	req.ID = s.store.data.NextHookID
	s.store.data.NextHookID++
	s.store.data.Hooks[p.ID] = append(s.store.data.Hooks[p.ID], &req)
	if err := s.store.saveLocked(); err != nil {
		s.store.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}
	s.store.mu.Unlock()
	writeJSON(w, http.StatusCreated, req)
}

func stripAPIPrefix(escapedPath string) string {
	for _, prefix := range []string{"/api/v4", "/api/v1"} {
		if escapedPath == prefix {
			return "/"
		}
		if strings.HasPrefix(escapedPath, prefix+"/") {
			return strings.TrimPrefix(escapedPath, prefix)
		}
	}
	return escapedPath
}

func splitNonEmpty(p string) []string {
	parts := strings.Split(strings.Trim(p, "/"), "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes))
	if err != nil {
		return err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil
	}
	return json.Unmarshal(trimmed, dst)
}

func readBodyString(r *http.Request) string {
	if r.Body == nil {
		return ""
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes))
	if err != nil {
		return ""
	}
	return string(raw)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	raw, err := json.Marshal(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, writeErr := w.Write(raw); writeErr != nil {
		log.Printf("[fakegit] 写入响应失败: %v", writeErr)
	}
}
