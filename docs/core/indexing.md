---
topic: indexing
status: stable
last-verified: 2026-11-30
related-code:
  - backend/internal/es/index.go
  - backend/internal/es/client.go
  - backend/internal/es/synonyms.txt
  - backend/cmd/import/main.go
  - backend/internal/config/config.go
related-core:
  - docs/core/data-model.md
  - docs/core/search-ranking.md
  - docs/core/deployment.md
---

# 索引：mapping、分詞與 alias 切換

> **摘要**
>
> - 範圍：ES index settings / mapping、analyzer、同義詞、BM25 參數、`_meta`、匯入與 alias 發布流程。
> - 每次正式匯入都建新的實體索引 `<alias>-<UnixNano>`，所有 Bulk 成功後才原子切換 alias；舊索引保留不刪。
> - 中文用 `standard` tokenizer + `cjk_bigram`；同義詞只在查詢端 analyzer `blog_synonyms` 生效，但詞庫寫在索引 settings 內。
> - 開放問題：無。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- `internal/es` 是唯一與 Elasticsearch 溝通的套件，ES 請求以 `map[string]any` 手寫 JSON DSL，方便對照官方文件。
- `cmd/import` 負責匯入流程的順序與失敗處理。
- 不負責：查詢 DSL（見 [search-ranking](./search-ranking.md)）、chunk 內容（見 [data-model](./data-model.md)）。

## 2. 規格 / 合約

### 2.1 命名

| 名稱 | 格式 | 例 |
| --- | --- | --- |
| alias | `<SEARCH_INDEX_PREFIX>-<strategy>` | `natsusaka-search-section` |
| 實體索引 | `<alias>-<UnixNano>` | `natsusaka-search-section-17…` |
| ES `_id` | `chunk_id` | `posts/zh/basic-docker/0001` |

- `SEARCH_INDEX_PREFIX` 規則見 [deployment](./deployment.md)。

### 2.2 匯入流程

```mermaid
sequenceDiagram
  participant CLI as cmd/import
  participant E as embedding
  participant ES as Elasticsearch
  CLI->>ES: PUT <alias>-<UnixNano>（settings + mapping + _meta）
  loop 每批 chunk
    CLI->>E: POST /v1/embeddings（--lexical-only 時略過）
    CLI->>ES: POST <index>/_bulk
  end
  CLI->>ES: POST <index>/_refresh
  CLI->>ES: POST /_aliases（remove <alias>-* → add <index>）
```

- 批次預設 8 筆；`document` 策略且需要向量時預設 1 筆。設定名稱見 [deployment](./deployment.md) §2.1。
- 任一批 embedding 或 Bulk 失敗 → 回傳 `index <name> not published`，alias 不動，已建立的實體索引留在 ES。
- Bulk 回應的 item 數不等於送出數，或任一 item status ≥ 300 → 失敗。
- 第一次發布時 `remove` 回 404 `aliases_not_found_exception`、`add` 回 200 → 視為成功。
- 舊實體索引不會被刪除；程式內沒有清理邏輯。

### 2.3 匯入旗標

| 旗標 | 預設 | 驗證 |
| --- | --- | --- |
| `--source` | 專案旁的 `Natsusaka-blog` | — |
| `--base-url` | `https://natsusaka.dev` | 見 data-model |
| `--strategy` | `section` | `section` / `document` |
| `--max-chars` | 950 | > 0 |
| `--dry-run` | false | 只印 NDJSON |
| `--lexical-only` | false | 不建向量欄位 |
| `--bm25-k1` | 1.2 | ≥ 0、有限 float32 |
| `--bm25-b` | 0.75 | 0 – 1 |

- `make compare` = `--strategy document`；額外參數由 `ARGS` 傳入。
- 表內列出內建值。可用 `.env` 調整匯入設定，再用旗標覆寫這一次的執行。

### 2.4 Settings

| 項目 | 值 |
| --- | --- |
| shards / replicas | 預設 1 / 0 |
| similarity `blog_bm25` | `BM25`，k1 / b 取自旗標 |
| analyzer `blog_text` | `standard` + `cjk_width`、`lowercase`、`cjk_bigram` |
| analyzer `blog_synonyms` | `blog_text` 的 filter + `blog_synonym_filter` |
| `blog_synonym_filter` | `synonym_graph`，`lenient: false` |

- 同義詞規則來自 `synonyms.txt`（`go:embed`），每行一條 Solr 格式等價詞組。
- 修改 `synonyms.txt` 後要重跑匯入（`go run` 會重新內嵌）建立新索引才會生效；API 執行檔不必重建，因為 analyzer 取自索引 settings。

### 2.5 Mapping

- `dynamic: strict`；`_meta` 存 `IndexInfo`（見 2.6）。

| 欄位 | 型別 | 備註 |
| --- | --- | --- |
| `chunk_id`、`doc_id`、`kind`、`locale`、`slug` | `keyword` | |
| `title`、`section`、`content` | `text` | `blog_text` + `blog_bm25` |
| `tags` | `keyword` | 子欄位 `tags.search` 為 text |
| `published` | `date` | `strict_date` |
| `url`、`source` | `keyword` | 不索引、無 doc_values |
| `chunk_no` | `integer` | |
| `embedding` | `dense_vector` | cosine；只在有維度時建立 |

- `--lexical-only` 時 `IndexInfo.Dimensions = 0`，mapping 不含 `embedding`。

### 2.6 `_meta`（IndexInfo）

| JSON 欄位 | 內容 |
| --- | --- |
| `index` | 讀取時填入實體索引名 |
| `model`、`dimensions` | 匯入時的模型；純文字為空 / 0 |
| `strategy` | `section` / `document` |
| `max_chars` | 只在 section 策略寫入 |
| `docs`、`chunks` | 文件數、chunk 數 |
| `bm25_k1`、`bm25_b` | BM25 參數 |

- API 以 `GET <alias>/_mapping` 讀回；alias 後面不是剛好一個索引 → 錯誤。

### 2.7 HTTP client

- 逾時由 `SEARCH_ES_TIMEOUT` 控制，預設 35 秒。
- 非 2xx → `*es.Error{Status, Reason}`，`Reason` 取 ES 回應的 `error.reason`，讀取上限 8 KB。
- `_bulk` 以 `application/x-ndjson` 送出，其他請求為 `application/json`。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| alias 命名 | `backend/internal/config/config.go:177` `Alias` |
| 實體索引命名 | `backend/cmd/import/main.go:68` |
| 匯入流程與批次大小 | `backend/cmd/import/main.go:31` `run` |
| 內嵌同義詞 | `backend/internal/es/index.go:16` |
| IndexInfo | `backend/internal/es/index.go:19` |
| 建索引 | `backend/internal/es/index.go:31` `CreateIndex` |
| 讀 `_meta` | `backend/internal/es/index.go:72` `Info` |
| Bulk | `backend/internal/es/index.go:92` `Bulk` |
| alias 切換 | `backend/internal/es/index.go:132` `Publish` |
| ES HTTP 與錯誤 | `backend/internal/es/client.go:44` `request` |
| 同義詞詞庫 | `backend/internal/es/synonyms.txt` |

## 4. 不變式

1. 匯入只寫入新建立的實體索引，不直接寫入 alias 或既有索引。
2. alias 只在所有 Bulk 成功且 `_refresh` 完成後才切換。
3. alias 切換使用單一 `/_aliases` 請求（remove + add），同一時間 alias 只指向一個實體索引。
4. Mapping 為 `dynamic: strict`；`Chunk` 新增 JSON 欄位時必須同步在 `CreateIndex` 加上 mapping。
5. `title`、`section`、`content`、`tags.search` 使用 `blog_text` analyzer 與 `blog_bm25` similarity。
6. ES `_id` 等於 `chunk_id`。

## 5. 延伸閱讀

- 相關 core：[data-model](./data-model.md)、[search-ranking](./search-ranking.md)、[deployment](./deployment.md)
- 外部資源：Elasticsearch 官方文件的 CJK bigram token filter、Synonym graph token filter、Aliases 章節
