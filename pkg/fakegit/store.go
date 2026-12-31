package fakegit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Group 表示仿真 GitLab 群组。
type Group struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	FullPath string `json:"full_path"`
	ParentID *int64 `json:"parent_id,omitempty"`
}

// Project 表示仿真 GitLab 项目。
type Project struct {
	ID                int64     `json:"id"`
	Name              string    `json:"name"`
	Path              string    `json:"path"`
	PathWithNamespace string    `json:"path_with_namespace"`
	NamespaceID       int64     `json:"namespace_id"`
	DefaultBranch     string    `json:"default_branch"`
	Description       string    `json:"description"`
	Visibility        string    `json:"visibility"`
	MainLanguage      string    `json:"main_repository_language"`
	CreatedAt         time.Time `json:"created_at"`
}

// ProtectedBranch 表示保护分支规则。
type ProtectedBranch struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	PushAccessLevel   int    `json:"push_access_level"`
	MergeAccessLevel  int    `json:"merge_access_level"`
	DevelopersCanPush bool   `json:"developers_can_push"`
}

// MRNote 表示 Merge Request 评论。
type MRNote struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	Author    UserBrief `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}

// UserBrief 表示简洁用户信息。
type UserBrief struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

// MergeRequest 表示仿真 Merge Request。
type MergeRequest struct {
	ID                 int64     `json:"id"`
	IID                int64     `json:"iid"`
	ProjectID          int64     `json:"project_id"`
	Title              string    `json:"title"`
	Description        string    `json:"description"`
	State              string    `json:"state"`
	SourceBranch       string    `json:"source_branch"`
	TargetBranch       string    `json:"target_branch"`
	RemoveSourceBranch bool      `json:"remove_source_branch"`
	Author             UserBrief `json:"author"`
	WebURL             string    `json:"web_url"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	Notes              []MRNote  `json:"notes,omitempty"`
}

// Member 表示项目成员。
type Member struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Name        string `json:"name"`
	AccessLevel int    `json:"access_level"`
}

// Hook 表示项目 Webhook 注册记录。
type Hook struct {
	ID                  int64  `json:"id"`
	URL                 string `json:"url"`
	MergeRequestsEvents bool   `json:"merge_requests_events"`
	PushEvents          bool   `json:"push_events"`
}

// MockEvent 记录发往 /_mock/* 的外部回调与邮件通知。
type MockEvent struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"`
	Path      string    `json:"path"`
	Body      string    `json:"body"`
	Timestamp time.Time `json:"timestamp"`
}

type persistedState struct {
	NextGroupID       int64                        `json:"next_group_id"`
	NextProjectID     int64                        `json:"next_project_id"`
	NextMRID          int64                        `json:"next_mr_id"`
	NextNoteID        int64                        `json:"next_note_id"`
	NextHookID        int64                        `json:"next_hook_id"`
	NextProtectID     int64                        `json:"next_protect_id"`
	Groups            []*Group                     `json:"groups"`
	Projects          []*Project                   `json:"projects"`
	ProtectedBranches map[int64][]*ProtectedBranch `json:"protected_branches"`
	MergeRequests     map[int64][]*MergeRequest    `json:"merge_requests"`
	Members           map[int64][]*Member          `json:"members"`
	Hooks             map[int64][]*Hook            `json:"hooks"`
}

type store struct {
	mu         sync.RWMutex
	statePath  string
	data       persistedState
	mockEvents []MockEvent
	nextMockID int64
}

func newStore(dataDir string) (*store, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建 dataDir 失败: %w", err)
	}
	s := &store{
		statePath: filepath.Join(dataDir, "state.json"),
		data: persistedState{
			NextGroupID:       100,
			NextProjectID:     2000,
			NextMRID:          1,
			NextNoteID:        1,
			NextHookID:        1,
			NextProtectID:     1,
			Groups:            []*Group{},
			Projects:          []*Project{},
			ProtectedBranches: map[int64][]*ProtectedBranch{},
			MergeRequests:     map[int64][]*MergeRequest{},
			Members:           map[int64][]*Member{},
			Hooks:             map[int64][]*Hook{},
		},
		nextMockID: 1,
	}
	if raw, err := os.ReadFile(s.statePath); err == nil {
		if uErr := json.Unmarshal(raw, &s.data); uErr != nil {
			return nil, fmt.Errorf("解析状态文件 %s 失败: %w", s.statePath, uErr)
		}
		s.ensureMapsLocked()
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("读取状态文件 %s 失败: %w", s.statePath, err)
	}
	return s, nil
}

func (s *store) ensureMapsLocked() {
	if s.data.ProtectedBranches == nil {
		s.data.ProtectedBranches = map[int64][]*ProtectedBranch{}
	}
	if s.data.MergeRequests == nil {
		s.data.MergeRequests = map[int64][]*MergeRequest{}
	}
	if s.data.Members == nil {
		s.data.Members = map[int64][]*Member{}
	}
	if s.data.Hooks == nil {
		s.data.Hooks = map[int64][]*Hook{}
	}
	if s.data.NextGroupID <= 0 {
		s.data.NextGroupID = 100
	}
	if s.data.NextProjectID <= 0 {
		s.data.NextProjectID = 2000
	}
	if s.data.NextMRID <= 0 {
		s.data.NextMRID = 1
	}
	if s.data.NextNoteID <= 0 {
		s.data.NextNoteID = 1
	}
	if s.data.NextHookID <= 0 {
		s.data.NextHookID = 1
	}
	if s.data.NextProtectID <= 0 {
		s.data.NextProtectID = 1
	}
}

func (s *store) saveLocked() error {
	raw, err := json.MarshalIndent(&s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化状态失败: %w", err)
	}
	tmpPath := s.statePath + ".tmp"
	if err := os.WriteFile(tmpPath, raw, 0o644); err != nil {
		return fmt.Errorf("写入临时状态文件失败: %w", err)
	}
	if err := os.Rename(tmpPath, s.statePath); err != nil {
		return fmt.Errorf("原子替换状态文件失败: %w", err)
	}
	return nil
}

func (s *store) recordMockEvent(kind, reqPath, body string) MockEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	evt := MockEvent{
		ID:        s.nextMockID,
		Kind:      kind,
		Path:      reqPath,
		Body:      body,
		Timestamp: time.Now(),
	}
	s.nextMockID++
	s.mockEvents = append(s.mockEvents, evt)
	if len(s.mockEvents) > 200 {
		s.mockEvents = s.mockEvents[len(s.mockEvents)-200:]
	}
	return evt
}

func (s *store) listMockEvents() []MockEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]MockEvent, len(s.mockEvents))
	copy(out, s.mockEvents)
	return out
}

func (s *store) clearMockEvents() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mockEvents = nil
}
