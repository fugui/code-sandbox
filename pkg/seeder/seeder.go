package seeder

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"code-sandbox/corpus"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	SandboxDeptCode    = "SANDBOX_DEMO_DEPT"
	SandboxDeptName    = "沙箱仿真研发部"
	SandboxBotUsername = "sandbox-bot"
	SandboxBotEmail    = "sandbox-bot@sandbox.local"
	SandboxProductID   = "CODE_SANDBOX"
	SandboxSourceType  = "sandbox"
)

// Summary 描述播种结果。
type Summary struct {
	DepartmentID         uint `json:"department_id"`
	BotUserID            uint `json:"bot_user_id"`
	ProductID            uint `json:"product_id"`
	SubsystemsUpserted   int  `json:"subsystems_upserted"`
	ModulesUpserted      int  `json:"modules_upserted"`
	RepositoriesUpserted int  `json:"repositories_upserted"`
}

// CleanSummary 描述隔离清理结果。
type CleanSummary struct {
	RepositoriesDeleted int64 `json:"repositories_deleted"`
	ArchElementsDeleted int64 `json:"arch_elements_deleted"`
	BotUserDeleted      int64 `json:"bot_user_deleted"`
	DepartmentDeleted   int64 `json:"department_deleted"`
}

// StatusSummary 描述当前数据库中沙箱记录统计。
type StatusSummary struct {
	RepositoryCount  int64    `json:"repository_count"`
	ArchElementCount int64    `json:"arch_element_count"`
	Repositories     []string `json:"repositories"`
}

// Up 幂等播种沙箱部门、机器人用户、CODE_SANDBOX 架构树及 4 个靶场仓记录。
func Up(ctx context.Context, db *gorm.DB, gitBaseURL string) (*Summary, error) {
	if db == nil {
		return nil, errors.New("db 不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	baseURL := strings.TrimRight(strings.TrimSpace(gitBaseURL), "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:9085"
	}

	sum := &Summary{}
	dept, err := ensureDepartment(ctx, db)
	if err != nil {
		return nil, err
	}
	sum.DepartmentID = dept.ID

	botUser, err := ensureBotUser(ctx, db, dept.ID)
	if err != nil {
		return nil, err
	}
	sum.BotUserID = botUser.ID

	product, err := ensureArchElement(ctx, db, ArchitectureElement{
		Identifier:  SandboxProductID,
		NameCn:      "现网仿真靶场",
		NameEn:      "Code Sandbox",
		Type:        "product",
		OwnerID:     &botUser.ID,
		Description: "用于封闭网络离线联调与演示的数字孪生产品树",
		CreatedBy:   &botUser.ID,
		UpdatedBy:   &botUser.ID,
	})
	if err != nil {
		return nil, err
	}
	sum.ProductID = product.ID

	subDefs := []struct {
		ID   string
		Name string
		En   string
	}{
		{ID: "SBX_MOTION", Name: "运动控制子系统", En: "Motion Control"},
		{ID: "SBX_TRADE", Name: "交易结算子系统", En: "Trade & Billing"},
		{ID: "SBX_RISK", Name: "风控评估子系统", En: "Risk Engine"},
	}
	subMap := make(map[string]*ArchitectureElement, len(subDefs))
	for _, sd := range subDefs {
		el, sErr := ensureArchElement(ctx, db, ArchitectureElement{
			Identifier:  sd.ID,
			NameCn:      sd.Name,
			NameEn:      sd.En,
			Type:        "subsystem",
			ParentID:    &product.ID,
			OwnerID:     &botUser.ID,
			Description: "沙箱子系统 " + sd.Name,
			CreatedBy:   &botUser.ID,
			UpdatedBy:   &botUser.ID,
		})
		if sErr != nil {
			return nil, sErr
		}
		subMap[sd.ID] = el
		sum.SubsystemsUpserted++
	}

	for _, spec := range corpus.Repos() {
		repoURL := fmt.Sprintf("%s/%s/%s.git", baseURL, spec.Namespace, spec.Name)
		subEl := subMap[spec.SubsystemKey]
		var subID *uint
		if subEl != nil {
			sid := subEl.ID
			subID = &sid
		}

		repo, rErr := upsertRepo(ctx, db, Repository{
			DepartmentID:     &dept.ID,
			Name:             spec.Name,
			ProjectID:        strconv.FormatInt(spec.ProjectID, 10),
			URL:              repoURL,
			HTTPURL:          repoURL,
			OwnerID:          botUser.ID,
			Branch:           "main",
			SubsystemID:      subID,
			ServiceGroup:     spec.SubsystemKey,
			IsActive:         true,
			SourceType:       SandboxSourceType,
			ManagedGroupPath: spec.Namespace,
		})
		if rErr != nil {
			return nil, rErr
		}
		sum.RepositoriesUpserted++

		for _, modSubdir := range spec.Modules {
			modIdent := buildModuleIdentifier(spec.SubsystemKey, modSubdir)
			_, mErr := ensureArchElement(ctx, db, ArchitectureElement{
				Identifier:   modIdent,
				NameCn:       modShortName(modSubdir),
				NameEn:       modShortName(modSubdir),
				Type:         "module",
				ParentID:     subID,
				OwnerID:      &botUser.ID,
				RepoID:       &repo.ID,
				Subdirectory: modSubdir,
				Description:  fmt.Sprintf("%s/%s", spec.Name, modSubdir),
				CreatedBy:    &botUser.ID,
				UpdatedBy:    &botUser.ID,
			})
			if mErr != nil {
				return nil, mErr
			}
			sum.ModulesUpserted++
		}
	}

	return sum, nil
}

// Down 严格按沙箱命名空间与 source_type 清理数据，绝不误删业务库数据。
func Down(ctx context.Context, db *gorm.DB) (*CleanSummary, error) {
	if db == nil {
		return nil, errors.New("db 不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	sum := &CleanSummary{}

	allowedNames := make([]string, 0, len(corpus.Repos()))
	for _, spec := range corpus.Repos() {
		allowedNames = append(allowedNames, spec.Name)
	}

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 删除 CODE_SANDBOX 产品树（module -> subsystem -> product，避免外键约束冲突）
		var product ArchitectureElement
		if pErr := tx.Where("identifier = ? AND type = ?", SandboxProductID, "product").First(&product).Error; pErr == nil {
			var subIDs []uint
			if sErr := tx.Model(&ArchitectureElement{}).Where("parent_id = ?", product.ID).Pluck("id", &subIDs).Error; sErr != nil {
				return sErr
			}
			if len(subIDs) > 0 {
				resMod := tx.Where("parent_id IN ?", subIDs).Delete(&ArchitectureElement{})
				if resMod.Error != nil {
					return resMod.Error
				}
				sum.ArchElementsDeleted += resMod.RowsAffected
				resSub := tx.Where("id IN ?", subIDs).Delete(&ArchitectureElement{})
				if resSub.Error != nil {
					return resSub.Error
				}
				sum.ArchElementsDeleted += resSub.RowsAffected
			}
			resProd := tx.Delete(&ArchitectureElement{}, product.ID)
			if resProd.Error != nil {
				return resProd.Error
			}
			sum.ArchElementsDeleted += resProd.RowsAffected
		} else if !errors.Is(pErr, gorm.ErrRecordNotFound) {
			return pErr
		}

		// 2. 删除沙箱 repositories（双重约束：source_type='sandbox' 且名称匹配内置靶场清单）
		resRepo := tx.Where("source_type = ? AND name IN ?", SandboxSourceType, allowedNames).Delete(&Repository{})
		if resRepo.Error != nil {
			return resRepo.Error
		}
		sum.RepositoriesDeleted = resRepo.RowsAffected

		// 3. 若机器人账号无其余仓库引用则删除
		var botUser User
		if uErr := tx.Where("email = ? AND username = ?", SandboxBotEmail, SandboxBotUsername).First(&botUser).Error; uErr == nil {
			var remainRepos int64
			if cErr := tx.Model(&Repository{}).Where("owner_id = ?", botUser.ID).Count(&remainRepos).Error; cErr != nil {
				return cErr
			}
			if remainRepos == 0 {
				resUser := tx.Delete(&User{}, botUser.ID)
				if resUser.Error != nil {
					return resUser.Error
				}
				sum.BotUserDeleted = resUser.RowsAffected
			}
		} else if !errors.Is(uErr, gorm.ErrRecordNotFound) {
			return uErr
		}

		// 4. 若沙箱部门无其余用户与仓库引用则删除
		var dept Department
		if dErr := tx.Where("dept_code = ? AND name = ?", SandboxDeptCode, SandboxDeptName).First(&dept).Error; dErr == nil {
			var remainUsers, remainRepos int64
			if cErr := tx.Model(&User{}).Where("department_id = ?", dept.ID).Count(&remainUsers).Error; cErr != nil {
				return cErr
			}
			if cErr := tx.Model(&Repository{}).Where("department_id = ?", dept.ID).Count(&remainRepos).Error; cErr != nil {
				return cErr
			}
			if remainUsers == 0 && remainRepos == 0 {
				resDept := tx.Delete(&Department{}, dept.ID)
				if resDept.Error != nil {
					return resDept.Error
				}
				sum.DepartmentDeleted = resDept.RowsAffected
			}
		} else if !errors.Is(dErr, gorm.ErrRecordNotFound) {
			return dErr
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return sum, nil
}

// Status 查询当前数据库中沙箱靶场记录状态。
func Status(ctx context.Context, db *gorm.DB) (*StatusSummary, error) {
	if db == nil {
		return nil, errors.New("db 不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var repos []Repository
	if err := db.WithContext(ctx).Where("source_type = ?", SandboxSourceType).Order("name asc").Find(&repos).Error; err != nil {
		return nil, err
	}
	names := make([]string, 0, len(repos))
	for _, r := range repos {
		names = append(names, r.Name)
	}
	var archCount int64
	if err := db.WithContext(ctx).Model(&ArchitectureElement{}).
		Where("identifier = ? OR identifier LIKE ?", SandboxProductID, "SBX_%").
		Count(&archCount).Error; err != nil {
		return nil, err
	}
	return &StatusSummary{
		RepositoryCount:  int64(len(repos)),
		ArchElementCount: archCount,
		Repositories:     names,
	}, nil
}

func ensureDepartment(ctx context.Context, db *gorm.DB) (*Department, error) {
	var dept Department
	err := db.WithContext(ctx).Where("dept_code = ? OR name = ?", SandboxDeptCode, SandboxDeptName).First(&dept).Error
	if err == nil {
		return &dept, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	dept = Department{
		Name:     SandboxDeptName,
		DeptCode: SandboxDeptCode,
		DeptPath: SandboxDeptName,
	}
	if err := db.WithContext(ctx).Create(&dept).Error; err != nil {
		return nil, fmt.Errorf("创建沙箱部门失败: %w", err)
	}
	return &dept, nil
}

func ensureBotUser(ctx context.Context, db *gorm.DB, deptID uint) (*User, error) {
	var u User
	err := db.WithContext(ctx).Where("email = ?", SandboxBotEmail).First(&u).Error
	if err == nil {
		return &u, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	u = User{
		Email:        SandboxBotEmail,
		Username:     SandboxBotUsername,
		Name:         "沙箱机器人",
		Password:     "!disabled-sandbox-account!",
		RegMethod:    "local",
		IsActive:     true,
		Roles:        datatypes.JSON(`["user"]`),
		DepartmentID: &deptID,
	}
	if err := db.WithContext(ctx).Create(&u).Error; err != nil {
		return nil, fmt.Errorf("创建沙箱机器人用户失败: %w", err)
	}
	return &u, nil
}

func ensureArchElement(ctx context.Context, db *gorm.DB, desired ArchitectureElement) (*ArchitectureElement, error) {
	var el ArchitectureElement
	err := db.WithContext(ctx).Where("identifier = ? AND type = ?", desired.Identifier, desired.Type).First(&el).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if cErr := db.WithContext(ctx).Create(&desired).Error; cErr != nil {
			return nil, fmt.Errorf("创建架构元素 %s 失败: %w", desired.Identifier, cErr)
		}
		return &desired, nil
	}
	if err != nil {
		return nil, err
	}
	updates := map[string]any{
		"name_cn":      desired.NameCn,
		"name_en":      desired.NameEn,
		"parent_id":    desired.ParentID,
		"owner_id":     desired.OwnerID,
		"repo_id":      desired.RepoID,
		"subdirectory": desired.Subdirectory,
		"description":  desired.Description,
		"updated_by":   desired.UpdatedBy,
	}
	if uErr := db.WithContext(ctx).Model(&el).Updates(updates).Error; uErr != nil {
		return nil, fmt.Errorf("更新架构元素 %s 失败: %w", desired.Identifier, uErr)
	}
	return &el, nil
}

func upsertRepo(ctx context.Context, db *gorm.DB, desired Repository) (*Repository, error) {
	var existing Repository
	err := db.WithContext(ctx).Where("name = ?", desired.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if cErr := db.WithContext(ctx).Create(&desired).Error; cErr != nil {
			return nil, fmt.Errorf("创建沙箱仓库 %s 失败: %w", desired.Name, cErr)
		}
		return &desired, nil
	}
	if err != nil {
		return nil, err
	}
	if existing.SourceType != SandboxSourceType {
		return nil, fmt.Errorf("仓库 %q 已存在且非沙箱记录 (source_type=%q)，拒绝覆盖", desired.Name, existing.SourceType)
	}
	updates := map[string]any{
		"department_id":      desired.DepartmentID,
		"project_id":         desired.ProjectID,
		"url":                desired.URL,
		"http_url":           desired.HTTPURL,
		"owner_id":           desired.OwnerID,
		"branch":             desired.Branch,
		"subsystem_id":       desired.SubsystemID,
		"service_group":      desired.ServiceGroup,
		"is_active":          desired.IsActive,
		"source_type":        SandboxSourceType,
		"managed_group_path": desired.ManagedGroupPath,
	}
	if uErr := db.WithContext(ctx).Model(&existing).Updates(updates).Error; uErr != nil {
		return nil, fmt.Errorf("更新沙箱仓库 %s 失败: %w", desired.Name, uErr)
	}
	return &existing, nil
}

func modShortName(subdir string) string {
	trimmed := strings.Trim(strings.ReplaceAll(subdir, "\\", "/"), "/")
	if idx := strings.LastIndex(trimmed, "/"); idx >= 0 {
		return trimmed[idx+1:]
	}
	return trimmed
}

func buildModuleIdentifier(subsystemKey, subdir string) string {
	short := strings.ToUpper(modShortName(subdir))
	return subsystemKey + "_" + short
}
