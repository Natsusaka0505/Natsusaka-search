---
topic: data-model
status: stable
last-verified: 2026-12-01
related-code:
  - backend/internal/corpus/corpus.go
  - backend/internal/corpus/corpus_test.go
  - backend/cmd/import/main.go
  - backend/internal/config/config.go
related-core:
  - docs/core/indexing.md
  - docs/core/search-ranking.md
---

# 資料模型：來源與 chunk

> **摘要**
>
> - 範圍：blog 來源目錄、frontmatter 驗證、`Chunk` 欄位、ID / URL 格式、兩種切塊策略；不含 ES mapping（見 [indexing](./indexing.md)）。
> - 搜尋單位是 chunk；`chunk_id` = `<kind>/<locale>/<slug>/<NNNN>`，可重複產生。
> - `section` 策略沿 Markdown 標題切段，預設每段最多 950 個 Unicode code points；`document` 策略整篇一筆。
> - 開放問題：無。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- `internal/corpus` 把 blog checkout 轉成 `[]Chunk`，不連線任何服務。
- 匯入 CLI 的 `--dry-run` 直接把結果以 NDJSON 印到 stdout。
- 不負責：向量計算、寫入 ES、查詢。

## 2. 規格 / 合約

### 2.1 來源目錄

- 根目錄由 `--source` 指定；未指定時用 `SEARCH_IMPORT_SOURCE`，內建預設 `../Natsusaka-blog`（相對專案根目錄，即專案旁邊的 checkout）。
- `--source` 或 shell 環境變數給的相對路徑以執行目錄為準；`make import` 的執行目錄是 `backend/`（見 [deployment](./deployment.md) §2.1）。
- 讀取路徑：`content/mdx_page/mdx_<kind>/<locale>/`

| 維度 | 值 | 讀取順序 |
| --- | --- | --- |
| `kind` | `posts`、`works` | posts → works |
| `locale` | `zh`、`en` | zh → en |

- 只讀一般檔案，副檔名 `.md` 或 `.mdx`；目錄、symlink 與其他副檔名略過。
- 任一目錄不存在 → 匯入失敗。
- 全部來源沒有任何 chunk → 匯入中止（`source has no visible searchable documents`）。

### 2.2 Frontmatter

| 欄位 | 型別 | 規則 |
| --- | --- | --- |
| `isShow` | bool | 必填；`false` 略過該檔 |
| `title` | string | 顯示時必填（去頭尾空白） |
| `link` | string | posts 必填；有值時須等於檔名 |
| `date` | string | 顯示時必填，`YYYY-MM-DD` |
| `description` | string | 選填；無正文時當內容 |
| `tags` | []string | 選填 |

- 檔案開頭的 UTF-8 BOM 會移除，`\r\n` 轉成 `\n`。
- 第一行不是 `---` → `missing YAML frontmatter`；沒有結尾 `---` → `unclosed YAML frontmatter`。
- 正文切不出任何段落時，以 `description` 做一筆 chunk；兩者都沒有 → 錯誤。

### 2.3 Chunk 欄位

| JSON 欄位 | 來源 / 規則 |
| --- | --- |
| `chunk_id` | `<doc_id>/<NNNN>`，從 0001 起 |
| `doc_id` | `<kind>/<locale>/<slug>` |
| `kind`、`locale` | 來源目錄 |
| `slug` | 檔名去副檔名 |
| `title` | frontmatter `title` |
| `section` | 標題路徑，以 ` › ` 連接 |
| `tags` | frontmatter `tags` |
| `published` | frontmatter `date` |
| `url` | 見 2.4 |
| `source` | 相對 `--source` 的路徑，`/` 分隔 |
| `chunk_no` | 1 起算的序號 |
| `content` | 純文字內容 |
| `embedding` | 向量；dry-run 與純文字匯入省略 |

- 同一個 `doc_id` 出現在兩個檔案 → 匯入失敗（`duplicate document`）。
- 向量輸入（`EmbeddingText`）：有 `section` 時 `title\nsection\n\ncontent`，否則 `title\n\ncontent`。

### 2.4 URL

- 組成：`<base-url>` + 語系前綴 + `/<kind>` + 可選的 `/<link>`。
- `--base-url` 預設取 `SEARCH_IMPORT_BASE_URL`（內建 `https://natsusaka.dev`），須為 http(s)，不可含帳密、query、fragment。

| 情境 | 結果 |
| --- | --- |
| zh 文章 `link: basic-docker` | `https://natsusaka.dev/posts/basic-docker` |
| en 文章 | `https://natsusaka.dev/en/posts/<link>` |
| zh 作品，沒有 `link` | `https://natsusaka.dev/works`（列表） |
| en 作品，沒有 `link` | `https://natsusaka.dev/en/works`（列表） |

- `link` 以 `url.PathEscape` 編碼。

### 2.5 切塊策略

| 策略 | 匯入指令 | alias 後綴 | 每篇 chunk 數 |
| --- | --- | --- | --- |
| `section` | `make import` | `-section` | 1 以上 |
| `document` | `make compare` | `-document` | 1 |

**共通：純文字抽取**（goldmark + GFM）

- 以頂層 AST 節點為一個 block，取出純文字後去頭尾空白；空 block 略過。
- Raw HTML 與 HTML block 整段略過。
- 程式碼區塊保留原文（不含 fence 標記）。
- 表格儲存格以 ` | ` 連接，每列換行。
- autolink 取顯示文字。

**section 策略**（`make import`）

- 遇到標題就先輸出目前累積的 block，再更新標題路徑：彈出層級 ≥ 新標題的項目後推入。
- 同一段標題下的 block 以 `\n\n` 串接，總長（含分隔的 2 字元）不超過 `--max-chars`（預設取 `SEARCH_IMPORT_MAX_CHARS`，內建 950，以 rune 計）。
- 單一 block 超過上限時切開，從 `limit-1` 往回找到 `limit/2`：
  1. 句尾字元 `。！？!?` 或換行，或後面接空白的 `.`
  2. 找不到 → 空白字元
  3. 再找不到 → 硬切在 `limit`
- 標題文字本身不進 `content`，只進 `section`。

**document 策略**（`make compare`）

- 標題視為一般 block，所有 block 以 `\n\n` 串成一筆；`section` 為空。
- 不套用 `--max-chars`。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| 匯入預設值（來源、base URL、策略、上限） | `backend/internal/config/config.go:141` – `backend/internal/config/config.go:144` |
| Chunk 結構 | `backend/internal/corpus/corpus.go:22` |
| 向量輸入文字 | `backend/internal/corpus/corpus.go:39` `EmbeddingText` |
| 掃描來源目錄 | `backend/internal/corpus/corpus.go:66` `Read` |
| 驗證與組 URL / ID | `backend/internal/corpus/corpus.go:113` `parse` |
| 讀 frontmatter | `backend/internal/corpus/corpus.go:156` `readFrontmatter` |
| 依策略切段 | `backend/internal/corpus/corpus.go:189` `splitMarkdown` |
| 純文字抽取 | `backend/internal/corpus/corpus.go:226` `plainText` |
| 合併到上限 | `backend/internal/corpus/corpus.go:270` `pack` |
| 切長 block | `backend/internal/corpus/corpus.go:294` `splitLongBlock` |
| CLI 旗標 | `backend/cmd/import/main.go:37` – `backend/cmd/import/main.go:44` |

## 4. 不變式

1. 同一份來源、同一組旗標重跑，`chunk_id` 與 `content` 完全相同（不含時間、亂數）。
2. `chunk_id` 符合 `^(posts|works)/(zh|en)/[^/]+/\d{4}$`。
3. section 策略下，由正文產生的每筆 `content` rune 數 ≤ `--max-chars`（以 `description` 代替正文的那一筆不受此限）。
4. `isShow: false` 的檔案不產生任何 chunk。
5. Raw HTML 不出現在 `content`。
6. `internal/corpus` 不發出任何網路請求。

## 5. 延伸閱讀

- 相關 core：[indexing](./indexing.md)、[search-ranking](./search-ranking.md)、[testing](./testing.md)
- 外部資源：<https://github.com/yuin/goldmark>
