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
