package model

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"toes/global"
)

// TestAccountListQueryEngine 回归测试：查询 DSL 引擎运行时生效性
// 背景 bug：MakeGormDbByQueryConfig 链式调用丢弃返回值，GORM v2 克隆语义下条件完全蒸发，
// /v1/account/list 的过滤曾长期静默失效（2026-12-20 实测发现并修复）。
func TestAccountListQueryEngine(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("/tmp/toes-int-test.db"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
db.Exec("CREATE TABLE IF NOT EXISTS user (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT NOT NULL UNIQUE, password TEXT, tel TEXT, email TEXT, state INTEGER DEFAULT 1, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP, deleted_at DATETIME)")
	if err := db.Exec("SELECT 1 FROM user LIMIT 1").Error; err != nil { t.Fatal("建表失败:", err) }
	db.Exec("DELETE FROM user")
	db.Exec("INSERT INTO user (username, password, state, created_at, updated_at) VALUES ('evelyn', 'x', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP), ('bob', 'x', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)")

	oldDB := global.DB
	global.DB = db
	defer func() { global.DB = oldDB }()

	must := func(cond bool, name string) {
		if !cond {
			t.Errorf("❌ %s", name)
		} else {
			t.Logf("✅ %s", name)
		}
	}

	// 1) exact 命中
	count, ret, err := AccountList(nil, &QueryConfigRequest{
		Query:  []*GormRule{{Opt: "exact", MaLocation: "username", ReStrList: []interface{}{"bob"}, Lcon: ""}},
		Deleted: 1, Limit: 10})
	must(err == nil && count == 1 && len(ret) == 1 && ret[0].Username == "bob", "exact 单条命中 (count=%d)", )

	// 2) exact 取反 → 排除 bob 只剩 evelyn
	count, ret, _ = AccountList(nil, &QueryConfigRequest{
		Query:  []*GormRule{{Opt: "exact", MaLocation: "username", ReStrList: []interface{}{"bob"}, Lcon: "", Rev: true}},
		Deleted: 1, Limit: 10})
	must(count == 1 && len(ret) == 1 && ret[0].Username == "evelyn", "rev 取反排除 (剩 %d 条)", )
}
