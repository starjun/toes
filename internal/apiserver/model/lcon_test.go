package model

import (
	"strings"
	"testing"
)

// TestLconCoerceWhitelist 锁档：lcon 仅允许 OR，其余输入一律收敛为 AND，
// 任何注入 payload 不得以原样逃逸进 SQL 片段。
func TestLconCoerceWhitelist(t *testing.T) {
	cases := []struct {
		name string
		lcon string
		want string // 期望拼进 SQL 的连接词
	}{
		{"小写or", "or", "OR "},
		{"大写OR", "OR", "OR "},
		{"带空格的Or", " Or ", "OR "},
		{"小写and", "and", "AND "},
		{"注入payload强制AND", "or 1=1 and password like", "AND "},
		{"任意串强制AND", "whatever tail", "AND "},
	}

	for _, tc := range cases {
		p := &QueryConfigRequest{
			Query: []*GormRule{
				{Opt: "exact", MaLocation: "username", ReStrList: []interface{}{"a"}, Lcon: "and"},
				{Opt: "exact", MaLocation: "email", ReStrList: []interface{}{"b"}, Lcon: tc.lcon},
			},
		}
		sql := p.MakeSqlByQueryConfig(map[string]interface{}{})

		if !strings.Contains(sql, tc.want) {
			t.Errorf("[%s] lcon=%q 产出 SQL=%q，期望包含 %q", tc.name, tc.lcon, sql, tc.want)
		}
		if strings.Contains(sql, "1=1") || strings.Contains(strings.ToUpper(sql), "PASSWORD LIKE") {
			t.Errorf("[%s] 注入内容逃逸进 SQL: %q", tc.name, sql)
		}
	}
}
