package service

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"path/filepath"
	"testing"

	"xorm.io/xorm"
)

// useTempDB 把 db.Engine 指向临时 SQLite 数据库，返回还原函数。
func useTempDB(t *testing.T) func() {
	t.Helper()
	engine, err := xorm.NewEngine("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("create temp engine: %v", err)
	}
	if err := engine.Sync(new(model.User)); err != nil {
		t.Fatalf("sync schema: %v", err)
	}
	orig := db.Engine
	db.Engine = engine
	return func() {
		db.Engine = orig
		_ = engine.Close()
	}
}

func TestUserTokenCache(t *testing.T) {
	defer useTempDB(t)()

	// 无记录 → 无缓存
	if _, ok := loadUserToken(1001); ok {
		t.Fatal("expected no token for unknown user")
	}

	// 保存（行走插入分支，自动建行）
	if err := saveUserToken(1001, "cn", "https://gf2-gacha-record/list?a=1", "Bearer first"); err != nil {
		t.Fatalf("save: %v", err)
	}
	tok, ok := loadUserToken(1001)
	if !ok {
		t.Fatal("expected token after save")
	}
	if tok.Server != "cn" || tok.URL != "https://gf2-gacha-record/list?a=1" || tok.Authorization != "Bearer first" {
		t.Fatalf("unexpected token: %+v", tok)
	}

	// 覆盖保存（行走更新分支）
	if err := saveUserToken(1001, "cn", "https://gf2-gacha-record/list?a=2", "Bearer second"); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	tok, _ = loadUserToken(1001)
	if tok.Authorization != "Bearer second" || tok.URL != "https://gf2-gacha-record/list?a=2" {
		t.Fatalf("expected overwritten token, got %+v", tok)
	}

	// 同一 UID 关联第二个服务器 → 不使用缓存（走抓包）
	intl := model.User{Uid: 1001, GameServer: "intl"}
	if _, err := db.Engine.Insert(&intl); err != nil {
		t.Fatalf("insert intl row: %v", err)
	}
	if _, ok := loadUserToken(1001); ok {
		t.Fatal("multi-server user should not use cache")
	}
	// 移除多余行恢复单服务器状态
	if _, err := db.Engine.ID(intl.Id).Delete(&model.User{}); err != nil {
		t.Fatalf("delete intl row: %v", err)
	}

	// clearUserToken 清除凭证但保留行及其他字段
	if err := saveUserToken(3003, "jp", "https://gf2-gacha-record-jp/list", "Bearer jp"); err != nil {
		t.Fatalf("save jp: %v", err)
	}
	clearUserToken(3003)
	if _, ok := loadUserToken(3003); ok {
		t.Fatal("token should be cleared")
	}
	var row model.User
	has, err := db.Engine.Where("uid = ?", 3003).Get(&row)
	if err != nil || !has {
		t.Fatalf("row should still exist, has=%v err=%v", has, err)
	}
	if row.GameServer != "jp" || row.LastBBSToken != "" || row.GachaRecordUrl != "" {
		t.Fatalf("unexpected row after clear: %+v", row)
	}

	// ClearTokenCache 清除全部凭证，其他字段不受影响
	if err := saveUserToken(1001, "cn", "https://gf2-gacha-record/list", "Bearer x"); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := ClearTokenCache(); err != nil {
		t.Fatalf("clear all: %v", err)
	}
	if _, ok := loadUserToken(1001); ok {
		t.Fatal("token should be cleared by ClearTokenCache")
	}
	row = model.User{} // xorm Get 会把结构体非零字段拼进条件，先清空
	has, err = db.Engine.Where("uid = ?", 1001).Get(&row)
	if err != nil || !has {
		t.Fatalf("row should still exist after clear all, has=%v err=%v", has, err)
	}
	if row.GameServer != "cn" {
		t.Fatalf("other fields should be preserved, got %+v", row)
	}
	// 幂等
	if err := ClearTokenCache(); err != nil {
		t.Fatalf("clear all again: %v", err)
	}
}
