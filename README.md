<div align="center">

# toes

**A config-driven REST micro-framework — written to be understood by humans and AI coding agents in one glance.**

![Go](https://img.shields.io/badge/go-1.22%2B-00ADD8)
[![CI](https://github.com/starjun/toes/actions/workflows/ci.yml/badge.svg)](https://github.com/starjun/toes/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Gin + GORM + SQLite-by-default · zero external services to boot

</div>

---

## 30-second quickstart

```bash
git clone https://github.com/starjun/toes && cd toes
cp configs/apiserver.yaml.example configs/apiserver.yaml

mkdir -p data && sqlite3 data/toes.db < docs/sqlite-init.sql   # one-time table setup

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

The `meta` array in the list response is table-ready metadata (field / title / orderable / enum hints) — front-end tables render directly from it.

## Highlights

- **Query-config DSL** — one endpoint covers every list page: `exact / contains / icontains / gt / gte / lt / lte / in`, per-rule negation (`rev`) and `AND/OR` composition (`lcon`), plus pagination, soft-delete scoping and column whitelist coercion. See `internal/apiserver/model/model.go`.
- **Anti-replay gateway** — `X-My-Time / X-My-Nonce / X-My-Sign` header middleware, switchable per config group. Dev defaults off for friction-free curl; production profiles flip them on.
- **Zero-config boot** — SQLite by default with self-healing `data/` and `logs/` directories on first run; MySQL is one config flip away. Passwords inside the config file can be AES-encrypted.
- **Observability built-in** — structured zap logs with per-request `traceid`, live CPU/mem/disk streaming over WebSocket, embedded `pprof`, and a crontab-style job runner.
- **Route → front-end contract** — the list API returns rendering metadata alongside data, so "one backend call = one ready table".

## Built for AI-assisted development

The repo carries a machine-readable self-description under [`.agent/`](.agent/):

| File | What an agent gets from it |
|---|---|
| `ARCHITECTURE.md` | layer diagram & calling conventions |
| `CODEMAP.md` | every route → handler → model chain |
| `QUICKSTART.md` | verified run steps |
| `ISSUES.md` | known problems, tracked like a flight recorder |

Point any coding agent at `.agent/` and it gains full project context in one file-read instead of crawling the tree. These docs were written *and runtime-verified* during development — e.g. the v0.1 query-engine fix (GORM chained-call return values were being discarded, silently dropping all WHERE conditions) was caught by the first-ever live run, fixed, and locked in with integration regression tests.

## Roadmap

**v0.1** — stabilization: live-run verified query engine, integration regression tests, Go 1.22 floor, CI matrix (1.22/1.23/1.24), MIT license, fresh-clone self-healing boot.

- LLM gateway primitives — SSE streaming, provider failover
- route → MCP server export — expose the REST surface as agent-callable tools
- OpenAPI 3.1 generation from the route table
- `toes new` scaffolding CLI

## License

[MIT](LICENSE) © 2026 starjun
