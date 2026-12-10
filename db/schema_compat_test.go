package db

import (
	"ElmoBeacon/model"
	"os"
	"path/filepath"
	"testing"

	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

// legacyTableName 在测试中指向 model.User 的真实表名。
var legacyTableName string

// legacyUser 与旧版 model.User 字段完全一致，表名与 model.User 相同，
// 用于生成迁移前的表结构。
type legacyUser struct {
	Id           int64
	Uid          uint64
	GameServer   string
	GameDataDir  string
	LastBBSToken string
}

func (legacyUser) TableName() string { return legacyTableName }

func openTestEngine(t *testing.T, path string) *xorm.Engine {
	t.Helper()
	engine, err := xorm.NewEngine("sqlite", path)
	if err != nil {
		t.Fatalf("open engine: %v", err)
	}
	engine.SetMapper(names.GonicMapper{}) // 与 db.InitDB 相同的映射器
	return engine
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	in, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	if err := os.WriteFile(dst, in, 0o644); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}

// useUserTableName 把 legacyUser 的表名指向 model.User 的表名，返回还原函数。
func useUserTableName(t *testing.T) func() {
	t.Helper()
	legacyTableName = names.GonicMapper{}.Obj2Table("User")
	return func() { legacyTableName = "" }
}

// TestMigrateLegacySchema 验证旧表结构升级到新模型：
// 启动时的 Sync 自动补齐 gacha_record_url 列，旧数据完好，且旧时代的 token 残留不会被误用。
func TestMigrateLegacySchema(t *testing.T) {
	defer useUserTableName(t)()

	engine := openTestEngine(t, filepath.Join(t.TempDir(), "legacy.db"))
	defer engine.Close()

	// 1. 构造旧版表结构并写入数据
	if err := engine.Sync(new(legacyUser)); err != nil {
		t.Fatalf("create legacy schema: %v", err)
	}
	if _, err := engine.Insert(&legacyUser{
		Uid:          1001,
		GameServer:   "cn",
		GameDataDir:  `D:\game\LocalCache\Data`,
		LastBBSToken: "log-era-token", // 早年从游戏日志读到的旧令牌
	}); err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	// 2. 模拟新版本启动：Sync 新模型
	if err := engine.Sync(new(model.User)); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// 3. 旧数据完好
	var u model.User
	has, err := engine.Where("uid = ?", 1001).Get(&u)
	if err != nil || !has {
		t.Fatalf("row lost after migration, has=%v err=%v", has, err)
	}
	if u.GameServer != "cn" || u.GameDataDir != `D:\game\LocalCache\Data` || u.LastBBSToken != "log-era-token" {
		t.Fatalf("legacy data damaged: %+v", u)
	}
	// 4. 新列已补齐且为空 —— 为空就保证 loadUserToken 判定“无凭证”，旧令牌不会被误用
	if u.GachaRecordUrl != "" {
		t.Fatalf("gacha_record_url should be empty after migration, got %q", u.GachaRecordUrl)
	}

	// 5. 迁移后可正常写入/读取新凭证
	u.LastBBSToken = "fresh-token"
	u.GachaRecordUrl = "https://gf2-gacha-record/list"
	if _, err := engine.ID(u.Id).AllCols().Update(&u); err != nil {
		t.Fatalf("update token: %v", err)
	}
	var u2 model.User
	if _, err := engine.ID(u.Id).Get(&u2); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if u2.LastBBSToken != "fresh-token" || u2.GachaRecordUrl == "" {
		t.Fatalf("token not persisted: %+v", u2)
	}

	// 6. Sync 幂等：重复执行不破坏数据
	if err := engine.Sync(new(model.User)); err != nil {
		t.Fatalf("re-sync: %v", err)
	}
	if _, err := engine.ID(u.Id).Get(&u2); err != nil || u2.GachaRecordUrl == "" {
		t.Fatalf("data lost after re-sync, err=%v row=%+v", err, u2)
	}
}

// TestMigrateRealDatabase 对仓库中真实的 ElmoBeacon.db 副本执行迁移验证。
// 不修改原文件：复制到临时目录后再操作。
func TestMigrateRealDatabase(t *testing.T) {
	defer useUserTableName(t)()

	src := filepath.Join("..", "ElmoBeacon.db")
	if _, err := os.Stat(src); err != nil {
		t.Skip("real database not found, skip")
	}

	dir := t.TempDir()
	dst := filepath.Join(dir, "ElmoBeacon.db")
	copyFile(t, src, dst)
	// 若存在 WAL/SHM 一并复制，保证副本完整
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(src + suffix); err == nil {
			copyFile(t, src+suffix, dst+suffix)
		}
	}

	engine := openTestEngine(t, dst)
	defer engine.Close()

	oldUsers, err := engine.Count(new(legacyUser)) // 只映射旧列，迁移前后都能查
	if err != nil {
		t.Fatalf("count legacy users: %v", err)
	}
	oldRecords, err := engine.Count(new(model.Record))
	if err != nil {
		t.Fatalf("count records: %v", err)
	}
	oldSettings, err := engine.Count(new(model.Setting))
	if err != nil {
		t.Fatalf("count settings: %v", err)
	}
	t.Logf("legacy db: users=%d records=%d settings=%d", oldUsers, oldRecords, oldSettings)

	// 新版本启动时的 Sync（给 user 表补新列）
	if err := engine.Sync(new(model.User), new(model.Record), new(model.Setting)); err != nil {
		t.Fatalf("migrate real db: %v", err)
	}

	newUsers, err := engine.Count(new(model.User))
	if err != nil {
		t.Fatalf("count users after migration: %v", err)
	}
	newRecords, err := engine.Count(new(model.Record))
	if err != nil {
		t.Fatalf("count records after migration: %v", err)
	}
	newSettings, err := engine.Count(new(model.Setting))
	if err != nil {
		t.Fatalf("count settings after migration: %v", err)
	}
	if newUsers != oldUsers || newRecords != oldRecords || newSettings != oldSettings {
		t.Fatalf("row counts changed: users %d→%d, records %d→%d, settings %d→%d",
			oldUsers, newUsers, oldRecords, newRecords, oldSettings, newSettings)
	}

	// 每行 user 都能读出，且新列为空（从未存过抓包凭证）
	var users []model.User
	if err := engine.Find(&users); err != nil {
		t.Fatalf("find users after migration: %v", err)
	}
	for _, u := range users {
		if u.GachaRecordUrl != "" {
			t.Errorf("unexpected gacha_record_url for uid=%d: %q", u.Uid, u.GachaRecordUrl)
		}
	}
}
