package seeder

import (
	"time"

	commonModels "code-common/backend/models"
	"gorm.io/datatypes"
)

// 复用 code-common/backend/models 共享实体，确保与 code-bench / code-shield / code-archdoc 表结构完全一致。
type Department = commonModels.Department
type User = commonModels.User
type Repository = commonModels.Repository

// ArchitectureElement 对应平台共享表 architecture_elements（与 code-bench/models/models.go 保持列兼容）。
type ArchitectureElement struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	Identifier        string         `gorm:"not null" json:"identifier"`
	NameCn            string         `gorm:"not null" json:"name_cn"`
	NameEn            string         `gorm:"not null" json:"name_en"`
	Type              string         `gorm:"not null" json:"type"` // product | subsystem | group | module
	ParentID          *uint          `json:"parent_id"`
	OwnerID           *uint          `json:"owner_id"`
	RepoID            *uint          `json:"repo_id"`
	Artifacts         string         `gorm:"type:text;default:''" json:"artifacts"`
	FDCode            string         `gorm:"size:10;default:''" json:"fd_code"`
	Subdirectory      string         `gorm:"default:''" json:"subdirectory"`
	RelatedDevelopers datatypes.JSON `json:"related_developers"`
	Description       string         `gorm:"default:''" json:"description"`
	CreatedBy         *uint          `gorm:"index" json:"created_by"`
	UpdatedBy         *uint          `gorm:"index" json:"updated_by"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

// TableName 显式指定共享表名。
func (ArchitectureElement) TableName() string {
	return "architecture_elements"
}

// ScopeDocRepoBinding 对应 code-archdoc 的 archdoc_scope_doc_repos 表（ADR-12）。
type ScopeDocRepoBinding struct {
	ID               uint       `gorm:"primaryKey" json:"id"`
	ScopeKey         string     `gorm:"size:128;not null;uniqueIndex" json:"scope_key"`
	ScopeLevel       string     `gorm:"size:24;not null;index" json:"scope_level"`
	ArchElementID    *uint      `gorm:"index" json:"arch_element_id"`
	RepoID           uint       `gorm:"not null;index" json:"repo_id"`
	DocRootPath      string     `gorm:"size:512;not null;default:''" json:"doc_root_path"`
	Branch           string     `gorm:"size:128;not null;default:''" json:"branch"`
	SyncMode         string     `gorm:"size:24;not null;default:'git_ssot'" json:"sync_mode"`
	RepoRole         string     `gorm:"size:24;not null;default:'docs_only';index" json:"repo_role"`
	AutoIndex        bool       `gorm:"not null;default:true" json:"auto_index"`
	LastSyncStatus   string     `gorm:"size:20;not null;default:'never'" json:"last_sync_status"`
	LastSyncedCommit string     `gorm:"size:64;not null;default:''" json:"last_synced_commit"`
	LastSyncedAt     *time.Time `json:"last_synced_at"`
	LastSyncError    string     `gorm:"type:text;not null;default:''" json:"last_sync_error"`
	LastSyncedCount  int        `gorm:"not null;default:0" json:"last_synced_count"`
	UpdatedBy        *uint      `json:"updated_by"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// TableName 显式指定 archdoc 作用域文档仓绑定表名。
func (ScopeDocRepoBinding) TableName() string {
	return "archdoc_scope_doc_repos"
}
