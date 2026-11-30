---
topic: search-ranking
status: stable
last-verified: 2026-11-30
related-code:
  - backend/internal/es/search.go
  - backend/internal/search/rank.go
  - backend/internal/search/http.go
  - backend/internal/embedding/client.go
related-core:
  - docs/core/indexing.md
  - docs/core/api.md
  - docs/core/frontend.md
---

# 檢索與排名：BM25、kNN、RRF

> **摘要**
>
> - 範圍：文字查詢 DSL、向量查詢、Go 端 RRF 融合、摘錄與 highlight、向量狀態判斷。
> - `/api/search` 只走 BM25 並以 `doc_id` collapse；`/api/lab` 同時取 BM25 與 kNN 候選，在 Go 以 `1 / (k + rank)` 融合。
> - 兩路使用相同的 `kind` / `locale` 篩選與同一個實體索引。
> - 開放問題：無。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- `internal/es` 組查詢 DSL 並解析 hits；`internal/search` 決定要跑哪幾路、怎麼融合。
- `internal/embedding` 產生查詢向量。
- 不負責：索引設定（見 [indexing](./indexing.md)）、HTTP 參數驗證（見 [api](./api.md)）。

## 2. 規格 / 合約

### 2.1 查詢參數（`es.Query`）

| 欄位 | 值 | 作用 |
| --- | --- | --- |
| `Text` | 1 – 300 字 | 查詢字串 |
| `Mode` | `keyword` / `synonym` | 選 analyzer |
| `Kind` | 空 / `posts` / `works` | `term` 篩選 |
| `Locale` | 空 / `zh` / `en` | `term` 篩選 |
| `Size` | 依端點 | 候選數 |

- `keyword` → `blog_text`；`synonym` → `blog_synonyms`。
- `Mode` 只影響 BM25；向量查詢不受影響。

### 2.2 BM25（Lexical）

- `multi_match` 使用 `best_fields`，`analyzer` 依 Mode。權重與 `tie_breaker` 可由 `.env` 調整，見 [deployment](./deployment.md) §2.1。
- `tie_breaker` 預設 `0.15`。

| 欄位 | 預設權重 |
| --- | --- |
| `title` | 3 |
| `section` | 2 |
| `tags.search` | 2 |
| `content` | 1 |

- 有篩選時包成 `bool { must: multi_match, filter: [...] }`。
- `_source` 排除 `embedding`。
- Highlight：只對 `content`，`fragment_size: 190`，1 個片段。
- Highlight 標記：開頭 `U+E000`、結尾 `U+E001`（私用區字元，前端轉成 `<mark>`）。
- `collapse: doc_id` 只在 `/api/search` 使用，每篇只留最佳 chunk。

### 2.3 kNN（Vector）

| 參數 | 值 |
| --- | --- |
| `field` | `embedding` |
| `k` | `Size` |
| `num_candidates` | 預設 `max(50, Size × 4)` |
| `filter` | 與 BM25 相同 |

- 查詢向量：模型名稱以 `qwen3-embedding:` 開頭（不分大小寫）時，查詢字串前面加上 instruct（`\n` 為換行）：

  ```text
  Instruct: Given a search query, retrieve relevant passages from a technical blog or project portfolio\nQuery: <查詢>
  ```

- 文件向量不加 instruct（見 [data-model](./data-model.md) `EmbeddingText`）。
- 候選數下限、乘數與查詢 instruct 都可由 `.env` 設定。

### 2.4 RRF 融合（`search.Fuse`）

- 每一路從第 1 名起算，貢獻 `1 / (rank_constant + rank)`；缺席的一路貢獻 0。
- 同一路出現重複 `_id` 時只計第一次。
- 排序：`rrf_score` 由大到小；同分時 `chunk_id` 字典序由小到大。
- 每筆保留兩路各自的 `rank`、原始 `score`、`rrf` 貢獻。

| 參數 | 預設 | 範圍 |
| --- | --- | --- |
| `window`（每路候選數） | 8 | 1 – 30 |
| `rank_constant` | 60 | 1 – 1000 |

省略參數時採用 `SEARCH_RRF_WINDOW` 與 `SEARCH_RRF_RANK_CONSTANT`。

### 2.5 各端點的檢索組合

| 端點 | BM25 | kNN | RRF | collapse | Size |
| --- | --- | --- | --- | --- | --- |
| `/api/search` | ✓ | — | — | ✓ | 預設 10 |
| `/api/lab` | ✓ | 條件 | 條件 | — | `window` |
| `/api/explain` | `_explain` | — | — | — | — |

- `/api/lab` 先用 `Info` 解析 alias 背後的實體索引名，之後 BM25、`_analyze`、kNN 都打該實體索引，避免匯入中途切換。
- `/api/explain` 對單一 chunk 跑與 BM25 相同的查詢；可帶 `index` 指定實體索引以重現分數。

### 2.6 向量狀態（`vector_status`）

| 值 | 條件 |
| --- | --- |
| `not_indexed` | 索引 `_meta.dimensions == 0` |
| `model_mismatch` | 索引的 model / dims ≠ API 設定 |
| `unavailable` | 查詢向量或 kNN 失敗（寫 log） |
| `ready` | kNN 成功，回傳 vector 與 fusion |

- 非 `ready` 時 `vector`、`fusion` 為空陣列，BM25 結果照常回傳。

### 2.7 摘錄

- 有 highlight → 用第一個片段。
- 沒有 → 取 `content` 前 230 個 rune，超過時去尾空白並加 `…`。

### 2.8 Embedding client

- `POST <SEARCH_EMBEDDING_URL>/v1/embeddings`，body `{model, input, encoding_format: "float"}`。
- 逾時由 `SEARCH_EMBEDDING_TIMEOUT` 控制，預設 3 分鐘。
- 回應須符合：筆數等於輸入、`index` 不重複且在範圍內、每筆維度等於設定、不可全為 0；否則錯誤。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| Highlight 標記 | `backend/internal/es/search.go:12` |
| Mode → analyzer | `backend/internal/es/search.go:35` `Analyzer` |
| 篩選 | `backend/internal/es/search.go:42` `filters` |
| BM25 DSL | `backend/internal/es/search.go:53` `lexicalQuery` |
| BM25 + highlight + collapse | `backend/internal/es/search.go:64` `Lexical` |
| kNN | `backend/internal/es/search.go:78` `Vector` |
| 分詞 | `backend/internal/es/search.go:116` `Analyze` |
| `_explain` | `backend/internal/es/search.go:125` `Explain` |
| RRF | `backend/internal/search/rank.go:23` `Fuse` |
| lab 流程與向量狀態 | `backend/internal/search/http.go:95` `lab` |
| 摘錄 | `backend/internal/search/http.go:233` `result` |
| 查詢 instruct | `backend/internal/embedding/client.go:25` `Query` |
| 向量回應檢查 | `backend/internal/embedding/client.go:36` `Embed` |

## 4. 不變式

1. RRF 貢獻公式固定為 `1 / (rank_constant + rank)`，rank 從 1 起算；缺席的一路貢獻 0。
2. 同分時以 `chunk_id` 遞增排序，結果可重現。
3. BM25 與 kNN 使用相同的 `kind` / `locale` 篩選。
4. `/api/lab` 的所有 ES 請求打同一個實體索引名，不打 alias。
5. 只有 `vector_status == "ready"` 時 `fusion` 才有內容。
6. 所有 `_search` 請求的 `_source` 都排除 `embedding`。
7. Highlight 標記只用 `U+E000` / `U+E001`，與 `frontend/src/App.tsx` 的 `Excerpt` 一致。

## 5. 延伸閱讀

- 相關 core：[indexing](./indexing.md)、[api](./api.md)、[frontend](./frontend.md)
- 論文：Cormack et al., *Reciprocal Rank Fusion outperforms Condorcet and individual Rank Learning Methods*（SIGIR 2009）
