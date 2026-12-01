---
topic: api
status: stable
last-verified: 2026-11-30
related-code:
  - backend/internal/search/http.go
  - backend/api/openapi.yaml
  - backend/api/docs.go
  - backend/cmd/api/main.go
  - frontend/src/api.ts
related-core:
  - docs/core/search-ranking.md
  - docs/core/frontend.md
---

# HTTP API

> **摘要**
>
> - 範圍：端點、參數驗證、回應與錯誤格式、OpenAPI；不含排名邏輯（見 [search-ranking](./search-ranking.md)）。
> - 4 個 JSON 端點，全部 `GET`、`Cache-Control: no-store`；錯誤一律 `{"error": "<繁中訊息>"}`。
> - 契約有三份要同步：Go struct、`backend/api/openapi.yaml`、`frontend/src/api.ts`。
> - 開放問題：無。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- `internal/search.Handler` 驗證參數、呼叫 `internal/es` / `internal/embedding`、組 JSON。
- `api` 套件提供 `/openapi.yaml`（`go:embed`）與 `/docs/` Swagger UI。
- 不負責：認證、CORS、速率限制（目前都沒有，服務只綁 loopback）。

## 2. 規格 / 合約

### 2.1 路由

| 方法與路徑 | 用途 |
| --- | --- |
| `GET /api/health` | ES 狀態與已匯入策略 |
| `GET /api/search` | 每篇最佳 chunk（BM25） |
| `GET /api/lab` | BM25、kNN、RRF 對照 |
| `GET /api/explain` | 單一 chunk 的 `_explain` |
| `GET /api/` | 其他 `/api/*` → 404 |
| `GET /openapi.yaml` | OpenAPI 3.0.3 |
| `GET /docs/` | Swagger UI（CDN） |
| `GET /` | 前端靜態檔或純文字說明 |

### 2.2 共通查詢參數

| 參數 | 必填 | 允許值 | 預設 |
| --- | --- | --- | --- |
| `q` | ✓ | 去空白後 1 – 300 rune | — |
| `mode` | | `keyword`、`synonym` | `keyword` |
| `strategy` | | `section`、`document` | `section` |
| `kind` | | `posts`、`works` | 不篩選 |
| `locale` | | `zh`、`en` | 不篩選 |

- `/api/health` 不吃參數。

### 2.3 各端點專屬參數

| 端點 | 參數 | 規則 |
| --- | --- | --- |
| `/api/lab` | `window` | 整數 1 – 30，預設 8 |
| `/api/lab` | `rank_constant` | 整數 1 – 1000，預設 60 |
| `/api/explain` | `id` | 必填，≤ 512 bytes，不含 CR / LF |
| `/api/explain` | `index` | 選填，見下 |

- `index` 須以 `<alias>-` 開頭、≤ 120 bytes、只含 `[a-z0-9-]`；省略時用 alias。
- `/api/lab` 省略評分參數時，採用 `SEARCH_RRF_WINDOW` 和 `SEARCH_RRF_RANK_CONSTANT`。

### 2.4 回應

| 端點 | 200 回應 |
| --- | --- |
| `/api/health` | `{status: "ready", indices: {section?, document?}}` |
| `/api/search` | `{results: Hit[]}`，預設最多 10 筆 |
| `/api/lab` | `Lab`（見 openapi.yaml） |
| `/api/explain` | ES `_explain` 原始 JSON |

- `indices` 的值是 `IndexInfo`（見 [indexing](./indexing.md) §2.6）；尚未匯入的策略不出現。
- `Hit` 欄位：`chunk_id`、`doc_id`、`kind`、`locale`、`title`、`section`、`tags`、`url`、`source`、`chunk_no`、`excerpt`、`score`。
- `tags` 可能為 `null`。

### 2.5 錯誤

| 狀態 | 情境 | `error` 訊息 |
| --- | --- | --- |
| 400 | 查詢長度不符 | `查詢需介於 1 到 300 字。` |
| 400 | mode / strategy / 篩選無效 | `搜尋模式、索引策略或篩選條件無效。` |
| 400 | 整數參數超界 | `<name> 需介於 <lo> 到 <hi>。` |
| 400 | `id` 無效 | `需要有效的 chunk ID。` |
| 400 | `index` 無效 | `無效的索引版本。` |
| 404 | ES 回 404 | `這個策略尚未匯入索引。…` |
| 404 | explain 找不到 | `找不到索引或這個 chunk。` |
| 404 | 未知 `/api/*` | `找不到 API。` |
| 502 | 其他 ES 錯誤 | `Elasticsearch 查詢失敗。…` |
| 503 | health 無法連 ES | `無法連線 Elasticsearch。` |

- 對使用者的訊息用繁體中文；`log.Printf` 寫入的內部錯誤用英文。
- 502 / 503 的詳細原因只寫 log，不回給前端。

### 2.6 回應標頭與 server 設定

- JSON：`Content-Type: application/json; charset=utf-8`、`Cache-Control: no-store`。
- Server 逾時預設為 `ReadHeaderTimeout` 5s、`WriteTimeout` 4min、`IdleTimeout` 1min。
- 收到 SIGINT / SIGTERM 後 graceful shutdown，預設最多 5 秒。逾時均可透過 `.env` 調整。
- 監聽位址由 `SEARCH_HTTP_ADDR` 決定（見 [deployment](./deployment.md)）。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| 回應 struct | `backend/internal/search/http.go:18` `Result`、`:33` `Lab` |
| 路由註冊 | `backend/internal/search/http.go:51` `Register` |
| health | `backend/internal/search/http.go:61` |
| search | `backend/internal/search/http.go:81` |
| lab | `backend/internal/search/http.go:95` |
| explain 與 `index` 驗證 | `backend/internal/search/http.go:156` |
| 共通參數驗證 | `backend/internal/search/http.go:191` `parseQuery` |
| 整數參數 | `backend/internal/search/http.go:213` `integer` |
| ES 錯誤對應 | `backend/internal/search/http.go:250` `upstreamError` |
| JSON 輸出 | `backend/internal/search/http.go:263` `writeJSON` |
| OpenAPI 規格 | `backend/api/openapi.yaml` |
| Swagger 頁 | `backend/api/docs.go:22` |
| Server timeout | `backend/cmd/api/main.go:34` |
| 前端型別鏡像 | `frontend/src/api.ts` |

## 4. 不變式

1. 所有 `/api/*` 端點只接受 `GET`。
2. 所有 JSON 回應帶 `Cache-Control: no-store`，經 `writeJSON` 輸出。
3. 錯誤回應的 body 只有 `{"error": string}` 一個欄位。
4. 參數驗證失敗回 400，不呼叫 ES。
5. 新增或修改端點、參數、回應欄位時，`backend/api/openapi.yaml` 與 `frontend/src/api.ts` 必須同一個變更內同步。
6. 回給前端的 `error` 訊息為繁體中文，不包含上游錯誤細節。

## 5. 延伸閱讀

- 相關 core：[search-ranking](./search-ranking.md)、[frontend](./frontend.md)、[deployment](./deployment.md)
- 執行中可看：<http://127.0.0.1:8080/docs/>、<http://127.0.0.1:8080/openapi.yaml>
