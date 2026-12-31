package seeder

import (
	"context"
	"testing"

	"code-common/backend/testdb"
)

func TestSeederUpStatusDownIsolated(t *testing.T) {
	db := testdb.SetupIsolatedDB(t, "code_sandbox", &Department{}, &User{}, &Repository{}, &ArchitectureElement{})
	ctx := context.Background()

	// 预先插入一条非沙箱业务仓，验证 Down 绝对不会误删
	bizRepo := Repository{
		Name:       "real-business-service",
		URL:        "https://git.internal/team/real-business-service.git",
		OwnerID:    1,
		Branch:     "main",
		SourceType: "manual",
		IsActive:   true,
	}
	if err := db.Create(&bizRepo).Error; err != nil {
		t.Fatalf("插入业务仓失败: %v", err)
	}

	// 第一次 Up
	sum1, err := Up(ctx, db, "http://127.0.0.1:9085")
	if err != nil {
		t.Fatalf("Up 失败: %v", err)
	}
	if sum1.RepositoriesUpserted != 4 || sum1.SubsystemsUpserted != 3 {
		t.Fatalf("播种数量异常: %+v", sum1)
	}

	// 第二次 Up 保持幂等
	if _, err := Up(ctx, db, "http://127.0.0.1:9085"); err != nil {
		t.Fatalf("幂等 Up 失败: %v", err)
	}

	st, err := Status(ctx, db)
	if err != nil {
		t.Fatalf("Status 失败: %v", err)
	}
	if st.RepositoryCount != 4 {
		t.Fatalf("期望 4 个沙箱仓，实际 %d", st.RepositoryCount)
	}

	// Down 清理并确认非沙箱业务仓完好
	clean, err := Down(ctx, db)
	if err != nil {
		t.Fatalf("Down 失败: %v", err)
	}
	if clean.RepositoriesDeleted != 4 {
		t.Fatalf("期望清理 4 个沙箱仓，实际 %d", clean.RepositoriesDeleted)
	}
	var remainBiz int64
	if err := db.Model(&Repository{}).Where("name = ?", "real-business-service").Count(&remainBiz).Error; err != nil {
		t.Fatalf("查询业务仓失败: %v", err)
	}
	if remainBiz != 1 {
		t.Fatalf("Down 误删了非沙箱业务仓！")
	}
}
