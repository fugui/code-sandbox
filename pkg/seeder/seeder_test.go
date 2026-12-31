package seeder

import (
	"context"
	"encoding/json"
	"regexp"
	"testing"

	"code-common/backend/depttree"
	"code-common/backend/testdb"
)

func TestSeederUpStatusDownIsolated(t *testing.T) {
	db := testdb.SetupIsolatedDB(t, "code_sandbox", &Department{}, &User{}, &Repository{}, &ArchitectureElement{})
	ctx := context.Background()

	// 预先插入非沙箱业务部门/用户/代码仓，验证 Down 绝不误删
	bizDept := Department{Name: "真实业务部门", DeptCode: "REAL_BIZ_DEPT", DeptPath: "真实业务部门"}
	if err := db.Create(&bizDept).Error; err != nil {
		t.Fatalf("插入业务部门失败: %v", err)
	}
	bizUser := User{
		Email:        "owner@company.local",
		Username:     "real-owner",
		Name:         "真实负责人",
		Password:     "x",
		DepartmentID: &bizDept.ID,
		IsActive:     true,
	}
	if err := db.Create(&bizUser).Error; err != nil {
		t.Fatalf("插入业务用户失败: %v", err)
	}
	bizRepo := Repository{
		Name:         "real-business-service",
		URL:          "https://git.internal/team/real-business-service.git",
		OwnerID:      bizUser.ID,
		DepartmentID: &bizDept.ID,
		Branch:       "main",
		SourceType:   "manual",
		IsActive:     true,
	}
	if err := db.Create(&bizRepo).Error; err != nil {
		t.Fatalf("插入业务仓失败: %v", err)
	}

	commits := map[string]string{
		"demo-cpp-motion-ctrl":  "1111111111111111111111111111111111111111",
		"demo-go-trade-gateway": "2222222222222222222222222222222222222222",
	}

	// 第一次 Up
	sum1, err := UpWithOptions(ctx, db, UpOptions{
		GitBaseURL:   "http://127.0.0.1:9085",
		CommitHashes: commits,
	})
	if err != nil {
		t.Fatalf("UpWithOptions 失败: %v", err)
	}
	if sum1.DepartmentsUpserted != 8 || sum1.UsersUpserted != 13 ||
		sum1.SubsystemsUpserted != 3 || sum1.GroupsUpserted != 5 ||
		sum1.ModulesUpserted != 15 || sum1.RepositoriesUpserted != 4 {
		t.Fatalf("播种数量异常: %+v", sum1)
	}

	// 验证三级部门树与 depttree.ResolveSubtreeIDs（1 根 + 3 部 + 4 组 = 8）
	var rootDept Department
	if err := db.Where("dept_code = ?", SandboxRootDeptCode).First(&rootDept).Error; err != nil {
		t.Fatalf("未找到沙箱根部门: %v", err)
	}
	if rootDept.LeaderID == nil || rootDept.ManagerEmpNo != "SBX1001" {
		t.Fatalf("根部门负责人回填异常: %+v", rootDept)
	}
	subIDs, err := depttree.ResolveSubtreeIDs(db, rootDept.ID)
	if err != nil {
		t.Fatalf("ResolveSubtreeIDs 失败: %v", err)
	}
	if len(subIDs) != 8 {
		t.Fatalf("期望部门子树共 8 个节点，实际 %d", len(subIDs))
	}

	// 验证 4 个仓均写入正确部门、Owner、Subsystem、RelatedMembers 与 CommitHash
	var cppRepo Repository
	if err := db.Where("name = ?", "demo-cpp-motion-ctrl").First(&cppRepo).Error; err != nil {
		t.Fatalf("未找到 demo-cpp-motion-ctrl: %v", err)
	}
	if cppRepo.LastCommitHash != commits["demo-cpp-motion-ctrl"] || cppRepo.SubsystemID == nil {
		t.Fatalf("cppRepo 元数据异常: %+v", cppRepo)
	}
	var members []uint
	if err := json.Unmarshal(cppRepo.RelatedMembers, &members); err != nil || len(members) != 3 {
		t.Fatalf("cppRepo RelatedMembers 异常: %s err=%v", string(cppRepo.RelatedMembers), err)
	}

	// 验证模块命名/FDCode/Artifacts 符合 code-bench 校验规范
	fdRe := regexp.MustCompile(`^FD\d{4}$`)
	var mods []ArchitectureElement
	if err := db.Where("identifier LIKE ?", "SBX_FM_%").Find(&mods).Error; err != nil {
		t.Fatalf("查询模块失败: %v", err)
	}
	if len(mods) != 15 {
		t.Fatalf("期望 15 个模块，实际 %d", len(mods))
	}
	for _, m := range mods {
		if !fdRe.MatchString(m.FDCode) || m.Artifacts == "" || m.RepoID == nil || m.Subdirectory == "" {
			t.Fatalf("模块 %s 元数据不完整: %+v", m.Identifier, m)
		}
		var devs []string
		if err := json.Unmarshal(m.RelatedDevelopers, &devs); err != nil || len(devs) == 0 {
			t.Fatalf("模块 %s RelatedDevelopers 异常: %s", m.Identifier, string(m.RelatedDevelopers))
		}
	}

	// 第二次 Up 保持幂等
	if _, err := Up(ctx, db, "http://127.0.0.1:9085"); err != nil {
		t.Fatalf("幂等 Up 失败: %v", err)
	}

	st, err := Status(ctx, db)
	if err != nil {
		t.Fatalf("Status 失败: %v", err)
	}
	if st.DepartmentCount != 8 || st.UserCount != 13 || st.RepositoryCount != 4 || st.ArchElementCount != 24 {
		t.Fatalf("Status 统计异常: %+v", st)
	}

	// Down 清理并确认非沙箱业务数据完好无损
	clean, err := Down(ctx, db)
	if err != nil {
		t.Fatalf("Down 失败: %v", err)
	}
	if clean.RepositoriesDeleted != 4 || clean.ArchElementsDeleted != 24 || clean.UsersDeleted != 13 || clean.DepartmentsDeleted != 8 {
		t.Fatalf("Down 清理数量异常: %+v", clean)
	}
	var remainBizRepo, remainBizUser, remainBizDept int64
	if err := db.Model(&Repository{}).Where("name = ?", "real-business-service").Count(&remainBizRepo).Error; err != nil {
		t.Fatalf("查询业务仓失败: %v", err)
	}
	if err := db.Model(&User{}).Where("email = ?", "owner@company.local").Count(&remainBizUser).Error; err != nil {
		t.Fatalf("查询业务用户失败: %v", err)
	}
	if err := db.Model(&Department{}).Where("dept_code = ?", "REAL_BIZ_DEPT").Count(&remainBizDept).Error; err != nil {
		t.Fatalf("查询业务部门失败: %v", err)
	}
	if remainBizRepo != 1 || remainBizUser != 1 || remainBizDept != 1 {
		t.Fatalf("Down 误删了非沙箱业务数据: repo=%d user=%d dept=%d", remainBizRepo, remainBizUser, remainBizDept)
	}
}
