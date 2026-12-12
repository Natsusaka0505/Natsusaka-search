---
topic: tech-stack
status: evolving
last-verified: 2026-12-13
related-code:
  - backend/go.mod
  - mise.toml
  - frontend/package.json
  - compose.yaml
  - scripts/fetch-model.sh
  - scripts/start-native-embeddings.sh
  - backend/api/docs.go
  - Makefile
related-core:
  - docs/core/architecture.md
  - docs/core/deployment.md
---

# 技術棧

> **摘要**
>
> - 範圍：語言、框架、套件版本、外部服務；不含部署細節（見 [deployment](./deployment.md)）。
> - 後端 Go 1.27 標準函式庫 `net/http`，依賴只有 godotenv、goldmark、yaml.v3。
> - 前端 React 19 + TypeScript 5.9 + Vite 7，無路由、狀態管理或 CSS 框架。
> - 版本：`go.mod`、`engines` 宣告最低版本，根目錄 `mise.toml` 固定 Go 1.27、Node 26（見 §2.2、§2.4）。
> - 開放問題：無。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- 記錄專案「用什麼、哪個版本」，新增或升級依賴時以本檔為準。
- 不負責：服務怎麼啟動、port、環境變數（見 [deployment](./deployment.md)）。

## 2. 規格 / 合約

### 2.1 後端

| 項目 | 版本 / 值 | 用途 |
| --- | --- | --- |
| Go | 1.27（`go.mod`、`mise.toml`） | 語言 |
| `net/http` | 標準函式庫 | HTTP server、ES / embedding client |
| `github.com/joho/godotenv` | v1.5.1 | 讀根目錄 `.env`（只在 `internal/config` 使用） |
| `github.com/yuin/goldmark` | v1.7.16 | Markdown AST、GFM 擴充 |
| `gopkg.in/yaml.v3` | v3.0.1 | 解析 frontmatter |

- module 名稱：`natsusaka-search`。
- 不使用 Elasticsearch 官方 Go client；ES 呼叫是手寫 JSON DSL（見 [indexing](./indexing.md)）。
- 路由使用 Go 1.22 的 `ServeMux` pattern（`GET /api/health`、`GET /{$}`）。

### 2.2 前端

| 項目 | 版本 | 類型 |
| --- | --- | --- |
| `react`、`react-dom` | 19.2.0 | dependencies |
| `typescript` | 5.9.3 | devDependencies |
| `vite` | ^7.3.1 | devDependencies |
| `@vitejs/plugin-react` | ^5.1.2 | devDependencies |
| `@types/node` | ^24.0.0 | devDependencies |

- Node.js 最低版本：`^20.19.0 || >=22.12.0`（Vite 7 需求），寫在 `package.json` 的 `engines`；npm 預設只警告、不擋安裝。
- 根目錄 `mise.toml` 以 `node = "26"` 固定 mise 在本專案使用的版本；2026-12-13 以 26.13.0 驗證 `make build`。
- 樣式：單一手寫 CSS（`frontend/src/style.css`），無 CSS 框架。
- 無路由、無狀態管理套件、無測試框架。

### 2.3 外部服務

| 服務 | 版本 / 來源 | 用途 |
| --- | --- | --- |
| Elasticsearch | 9.5.6（Docker image） | BM25、kNN、`_explain` |
| llama.cpp server（Docker） | `ghcr.io/ggml-org/llama.cpp:server` digest 固定 | embedding（Linux / CPU） |
| llama.cpp server（原生） | release `b12859` macos-arm64 | embedding（Apple Silicon） |
| Kibana（選用） | 9.5.6（Docker image，profile `kibana`） | 檢視索引、Dev Tools 查詢 |
| Qwen3 Embedding 0.6B | GGUF，sha256 固定 | 向量模型，1024 維 |
| Swagger UI | `swagger-ui-dist@5.31.0`（jsDelivr CDN） | `/docs/` API 文件 |

### 2.4 Go 版本與 macOS 連結

- `go.mod` 為 `go 1.27`，是最低版本；`GOTOOLCHAIN=auto` 時，本機 Go 比它舊就會自動下載符合的 toolchain。
- 根目錄 `mise.toml` 以 `go = "1.27"` 固定 mise 在本專案使用的版本；新 checkout 要先 `mise trust`。
- 舊版 go1.22.12 在 Darwin 27.2 預設連結出的執行檔缺少 Mach-O `LC_UUID`，dyld 拒絕執行（`missing LC_UUID load command`）。
- 當時由 `Makefile` 在 macOS 上傳入 `-ldflags=-B=gobuildid` 處理；升到 go 1.27 後已移除。
- go1.27.5 預設連結即可執行；驗證結果見 [testing](./testing.md) §2.4。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| Go 版本 | `backend/go.mod:3`、`mise.toml:2` |
| Go 依賴 | `backend/go.mod:6` – `backend/go.mod:8` |
| 前端依賴 | `frontend/package.json:11` – `frontend/package.json:22` |
| Node 版本 | `frontend/package.json:24`、`mise.toml:3` |
| ES image | `compose.yaml:4` |
| Kibana image | `compose.yaml:19` |
| llama.cpp image | `compose.yaml:36` |
| 原生 llama.cpp 版本 | `scripts/start-native-embeddings.sh:10` |
| 模型 sha256 | `scripts/fetch-model.sh:6` |
| Swagger UI 版本 | `backend/api/docs.go:28` |

## 4. 不變式

1. 後端 HTTP server 與 client 只使用標準函式庫 `net/http`，`go.mod` 不出現 HTTP 框架或 ES client 套件。
2. 前端 `dependencies` 只有 `react`、`react-dom`。
3. Docker image 與下載的二進位檔都固定版本（tag、digest 或 release 號），不使用 `latest`。
4. 模型與 llama.cpp 二進位下載後必須比對 sha256，不符就中止。

## 5. 延伸閱讀

- 相關 core：[architecture](./architecture.md)、[deployment](./deployment.md)、[testing](./testing.md)
- 外部資源：<https://pkg.go.dev/github.com/yuin/goldmark>
