---
topic: architecture
status: stable
last-verified: 2026-11-30
related-code:
  - backend/cmd/api/main.go
  - backend/cmd/import/main.go
  - backend/internal/
  - backend/api/
  - frontend/src/
  - frontend/vite.config.ts
  - Makefile
related-core:
  - docs/core/tech-stack.md
  - docs/core/data-model.md
  - docs/core/indexing.md
  - docs/core/search-ranking.md
  - docs/core/api.md
  - docs/core/frontend.md
---

# 架構

> **摘要**
>
> - 範圍：元件、資料流、Go 套件職責與依賴方向；細節分散在各主題 core。
> - 兩個 Go 執行檔：`cmd/import` 寫入 ES，`cmd/api` 讀 ES 並提供 React 畫面。
> - RRF 融合在 Go 計算，不使用 Elasticsearch 的 RRF retriever。
> - 開放問題：無。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- 搜尋 Natsusaka Blog（另一個 repo `Natsusaka-blog` 的 Markdown）的文章與作品。
- 讓使用者逐筆追查 BM25、kNN、RRF 的原始分數與貢獻，是教學 / 實驗用途。
- 不負責：寫入或修改 blog 內容、使用者帳號、正式環境部署。

## 2. 規格 / 合約

### 2.1 元件

```mermaid
flowchart LR
  blog[("Natsusaka-blog<br/>Markdown")] --> importer["cmd/import"]
  importer -- "/v1/embeddings" --> emb["llama.cpp<br/>Qwen3 Embedding"]
  importer -- "建索引 / Bulk / alias" --> es[("Elasticsearch")]
  api["cmd/api"] -- "_search / _analyze / _explain" --> es
  api -- "查詢向量" --> emb
  web["React (Vite)"] -- "/api/*" --> api
```

| 元件 | 位置 | 角色 |
| --- | --- | --- |
| 匯入 CLI | `backend/cmd/import` | 讀 Markdown → chunk → 向量 → 索引 |
| API server | `backend/cmd/api` | JSON API、Swagger、靜態檔 |
| Elasticsearch | Docker `es` | 文字與向量索引 |
| Embedding 服務 | llama.cpp server | OpenAI 相容 `/v1/embeddings` |
| 前端 | `frontend/` | 搜尋與評分明細 UI |

### 2.2 Go 套件職責

| 套件 | 職責 |
| --- | --- |
| `internal/config` | 讀環境變數，匯入與 API 共用 |
| `internal/corpus` | 讀來源、frontmatter、切 chunk |
| `internal/embedding` | 呼叫 embedding 服務 |
| `internal/es` | ES HTTP、mapping、查詢 DSL |
| `internal/search` | HTTP handler、RRF |
| `api` | 內嵌 `openapi.yaml`、Swagger 頁 |

依賴方向（只能由上往下）：

```mermaid
flowchart TD
  cmd["cmd/api、cmd/import"] --> search["internal/search"]
  cmd --> apipkg["api"]
  search --> es["internal/es"]
  search --> embedding["internal/embedding"]
  search --> config["internal/config"]
  cmd --> es
  cmd --> embedding
  cmd --> config
  cmd --> corpus["internal/corpus"]
  es --> corpus
  search --> corpus
```

### 2.3 資料流

- **匯入**：`corpus.Read` → 每批 `embedding.Embed` → `es.Bulk` 到新實體索引 → `es.Publish` 切換 alias。詳見 [indexing](./indexing.md)。
- **查詢**：React → `/api/search` 或 `/api/lab` → `es.Lexical` / `es.Vector` → `search.Fuse`。詳見 [search-ranking](./search-ranking.md)。
- **開發模式**：Vite（5173）把 `/api`、`/docs`、`/openapi.yaml` proxy 到 Go（8080）。
- **單一 port 模式**：`SEARCH_WEB_DIR` 內有 `index.html` 時，Go 以 `GET /` 提供前端檔案。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| API 組裝與路由註冊 | `backend/cmd/api/main.go:21` `main` |
| 靜態檔 / 純文字首頁 | `backend/cmd/api/main.go:55` `static` |
| 匯入流程 | `backend/cmd/import/main.go:31` `run` |
| API handler 註冊 | `backend/internal/search/http.go:51` `Register` |
| Swagger / OpenAPI 路由 | `backend/api/docs.go:11` `Register` |
| Vite proxy | `frontend/vite.config.ts:4` |
| 指令入口 | `Makefile` |

## 4. 不變式

1. 只有 `internal/es` 發出 Elasticsearch HTTP 請求。
2. 只有 `internal/embedding` 發出 embedding 服務 HTTP 請求。
3. `internal/*` 不 import `cmd/*`；`internal/corpus` 不 import 其他 `internal/*` 套件。
4. RRF 分數由 `internal/search.Fuse` 計算，ES 查詢不使用 `rrf` retriever。
5. Go 程式只在 `internal/config` 讀環境變數（`os.Getenv`），匯入與 API 都透過 `config.Load()` 取得設定。

## 5. 延伸閱讀

- 相關 core：[tech-stack](./tech-stack.md)、[data-model](./data-model.md)、[indexing](./indexing.md)、[search-ranking](./search-ranking.md)、[api](./api.md)、[frontend](./frontend.md)
