<div align="center">

# toes

**配置驱动的 REST 微框架 —— 为人类与 AI 编程助手 alike，一次读透。**

![Go](https://img.shields.io/badge/go-1.22%2B-00ADD8)
[![CI](https://github.com/starjun/toes/actions/workflows/ci.yml/badge.svg)](https://github.com/starjun/toes/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Gin + GORM + 默认 SQLite · 零外部依赖启动

</div>

[English](README.md) | 简体中文

---

## 30 秒快速开始

```bash
git clone https://github.com/starjun/toes && cd toes
cp configs/apiserver.yaml.example configs/apiserver.yaml

mkdir -p data && sqlite3 data/toes.db < docs/sqlite-init.sql   # 首次建表

go build -o bin/apiserver ./cmd/apiserver
./bin/apiserver --config configs/apiserver.yaml
```

```bash
$ curl localhost:8080/healthz
{"message":"pong"}

$ curl -X POST localhost:8080/v1/account -H 'Content-Type: application/json' \
    -d '{"username":"evelyn","password":"123456","tel":"138","email":"evelyn@toes.dev","state":1}'
{"code":"0","message":"success ","data":null,"meta":null}

$ curl -X POST localhost:8080/v1/account/list -H 'Content-Type: application/json' \
    -d '{"query":[{"opt":"exact","maLocation":"username","reStrList":["evelyn"],"lcon":"and"}],"deleted":1,"limit":10}'
{"code":"0","message":"success","data":{"totalCount":1,"data":[{"username":"evelyn",...}]},"meta":[...]}
```

列表响应中的 `meta` 是表格化元数据（字段 / 标题 / 可排序 / 枚举提示），前端表格直接可渲染。

## 核心特性

- **查询 DSL** —— 一个接口覆盖所有列表页：`exact / contains / icontains / gt / gte / lt / lte / in`，逐条取反（`rev`）与 `AND/OR` 组合（`lcon`），附带分页、软删过滤与列名白名单收敛。见 `internal/apiserver/model/model.go`。
- **防重放网关** —— `X-My-Time / X-My-Nonce / X-My-Sign` 请求头中间件，配置组级开关。开发默认关闭保证 curl 零摩擦，生产配置一键打开。
- **零配置启动** —— 默认 SQLite，首次运行自愈 `data/`、`logs/` 目录；一行配置切换 MySQL；配置文件内密码支持 AES 加密。
- **内置可观测性** —— 结构化 zap 日志带逐请求 `traceid`、WebSocket 实时 CPU/内存/磁盘流、内嵌 `pprof`、crontab 风格任务调度。
- **路由 → 前端契约** —— 列表接口同时返回渲染元数据，"一次后端调用 = 一张就绪表格"。

## 为 AI 辅助开发而生

仓库在 [`.agent/`](.agent/) 下携带机器可读的自述文档：

| 文件 | 智能体从中获得 |
|---|---|
| `ARCHITECTURE.md` | 分层图与调用约定 |
| `CODEMAP.md` | 每条路由 → 处理器 → 模型的完整链路 |
| `QUICKSTART.md` | 已验证的运行步骤 |
| `ISSUES.md` | 已知问题，黑匣子式记录 |

让任何编程智能体先读 `.agent/`，一次文件读取即可获得完整项目上下文，无需爬整棵目录树。这些文档在开发过程中撰写 *并经运行时验证* —— 例如 v0.1 的查询引擎修复（GORM 链式调用返回值被丢弃，所有 WHERE 条件静默蒸发）正是框架史上第一次真实启动时发现的，随后修复并以集成回归测试锁定。

## 路线图

**v0.1** —— 稳定化：运行时验证的查询引擎、集成回归测试、Go 1.22 门槛、CI 矩阵（1.22/1.23/1.24）、MIT 许可、克隆即跑的自愈启动。

- LLM 网关原语 —— SSE 流式、多供应商故障切换
- 路由 → MCP server 导出 —— REST 面向智能体开放为工具
- 从路由表生成 OpenAPI 3.1
- `toes new` 脚手架 CLI

## 许可

[MIT](LICENSE) © 2026 starjun
