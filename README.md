# Natsusaka Search

用 Go、React 和 Elasticsearch 搜尋 Natsusaka Blog，並從 Markdown 追查每一筆 BM25、kNN 和 RRF 結果。第一版把融合分數算在 Go，React 的評分明細會保留 Elasticsearch 的原始候選和各路貢獻。

## 目錄

- `backend/cmd/import` 讀 Markdown、解析 YAML frontmatter、切 chunk、產生向量並批次匯入。
- `backend/cmd/api` 啟動 Go HTTP API，也能提供已建置的 React 畫面。
- `backend/internal/corpus` 負責資料來源、章節結構與可重複的 chunk ID。
- `backend/internal/es` 保留可讀的 Elasticsearch JSON DSL、分詞和同義詞規則。
- `backend/internal/embedding` 呼叫本機 llama.cpp 的 embedding API，產生文件與查詢向量。
- `backend/internal/search` 處理查詢、回傳原始評分，並用 Go 實作 RRF。
- `backend/api/openapi.yaml` 是 Go 提供的 OpenAPI 文件。
- `frontend` 是 React、TypeScript 和 Vite。根目錄有 Docker Compose 和 Makefile。

## 啟動

需要可執行中的 Docker Desktop 或其他 Docker 引擎、Docker Compose、Go 1.27 以上，以及符合 Vite 7 需求的 Node.js（20.19+ 或 22.12+）。根目錄 `mise.toml` 固定 Go 1.27 和 Node 26，用 mise 的話先執行 `mise trust` 和 `mise install`。以下指令在專案根目錄執行。預設讀取旁邊的 `Natsusaka-blog` checkout。

先執行 `npm --prefix frontend ci`，再選一種向量服務的啟動方式。

- **Apple Silicon** 執行 `make es`，另開終端機執行 `make embedding-native`。等 `http://127.0.0.1:11435/health` 回傳 `ok`。
- **Docker** 執行 `make up`，由 Compose 啟動 Elasticsearch 和 llama.cpp CPU 推論服務。

兩種方式都會驗證本機 Qwen3 Embedding 0.6B 模型（約 639 MB），並使用 11435。向量服務就緒後執行 `make import` 匯入章節版，`make compare` 匯入整篇版。兩者使用獨立的索引 alias。CPU 計算較長整篇文章的向量需要一些時間。

若要先練習純文字搜尋，執行 `make es` 和 `make import ARGS=--lexical-only` 即可。

開兩個終端機，分別執行 `make api` 和 `make web`。介面在 [本機 React](http://127.0.0.1:5173)，Swagger UI 在 [Go API](http://127.0.0.1:8080/docs/)。Swagger UI 的畫面依賴 CDN，[OpenAPI YAML](http://127.0.0.1:8080/openapi.yaml) 直接由本機提供。

也可以執行 `make build`，再從根目錄執行 `./bin/natsusaka-search`，把 API 和 React 都從 8080 提供。Compose 把 ES 和向量服務綁定在本機 loopback。ES 在這套本機配置停用認證。

### 用 Kibana 查看 Elasticsearch

執行 `make kibana`，等 Compose 顯示服務就緒後開啟 [本機 Kibana](http://127.0.0.1:5601)。這個指令會一併啟動 Elasticsearch，已匯入的索引可以直接查看。`make kibana` 透過 Compose 的選用 profile 啟用 Kibana。若要更換主機埠，可在根目錄的 `.env` 設定 `SEARCH_KIBANA_PORT`。

在 Kibana 開啟 **Dev Tools → Console**，先找出索引 alias，再用它查看索引設定與同義詞分詞結果。下例請將 `<section-alias>` 換成第一個指令列出的章節版 alias。

```http
GET /_cat/aliases?v

GET /<section-alias>/_settings

POST /<section-alias>/_analyze
{
  "analyzer": "blog_synonyms",
  "text": "VCS"
}
```

只想關閉 Kibana 時執行 `docker compose --profile kibana stop kibana`。

## 動手練習

### 1. 匯入與切塊

```sh
make import ARGS="--dry-run"
make import ARGS="--dry-run --max-chars 400"
make compare ARGS="--dry-run"
```

匯入預覽的 stdout 是 NDJSON，統計寫到 stderr。比較 `basic-docker.md` 和 `tracklo.md` 的 `chunk_id`、`section` 和 `content`。章節版使用 Markdown AST，沿標題階層切段並盡量保留段落邊界。預設正文上限是 950 個 Unicode 字元（code points），目前用字元數方便重現實驗。沒有正文的作品以描述做一筆。匯入遵循 `isShow`，中文網址省略語系前綴，沒有詳情頁的作品連回作品列表。

要指定其他 checkout，可以從專案根目錄執行 `make import ARGS="--source /path/to/blog"`。每次正式匯入都先建立新的實體索引，確認所有 Bulk 項目成功後再更新 alias。刪除、隱藏或重切的舊 chunk 會退出目前的搜尋結果。舊索引仍保留，最新的實體索引名稱可以在 CLI 輸出找到。

### 2. BM25 與同義詞

搜尋 `Docker image`，在該回合打開「評分明細」，先看分詞和 BM25 原始分數，再點某一列查看 Elasticsearch 的 `_explain`。比較長度正規化時可用下面的指令重建章節版。

```sh
make import ARGS="--lexical-only --bm25-k1 1.2 --bm25-b 0"
```

預設是 `k1=1.2`、`b=0.75`，標題權重 3，章節和標籤權重 2，正文權重 1。用 `VCS` 切換兩種搜尋模式，查看 `blog_text` 和 `blog_synonyms` 產生的 token，以及「版本控制系統」的文章是否進入候選。詞庫在 `backend/internal/es/synonyms.txt`，修改後重跑匯入。文字版索引也可在評分明細查看 BM25，重跑 `make import` 可把預設設定和向量一起建回來。

### 3. 向量與 RRF

有向量的索引會同時顯示 BM25、kNN 和 RRF。兩路用相同的內容與語言篩選，各取候選窗內的 chunk，然後由 Go 用 `chunk_id` 對齊。

每路從第一名開始，以 `1 / (rank_constant + rank)` 累加，缺席的一路貢獻為零。試著把每路候選數從 8 改成 1，或把常數從 60 改成 10，再逐筆對帳。RRF 在 chunk 層運作。對話區的全文結果按 `doc_id` 顯示每篇最佳片段，方便回到原文。

## 設定與驗證

Go API 和匯入 CLI 啟動時都會讀取根目錄的 `.env`。新 checkout 可以執行 `cp .env.example .env`，或直接使用內建預設。匯入旗標和 API 查詢參數可覆寫對應設定，接著依序採用 shell 環境變數、`.env` 和內建預設。`.env` 的相對路徑以專案根目錄為準，shell 和旗標提供的相對路徑以執行目錄為準。

| 類別 | 變數 | 預設 |
| --- | --- | --- |
| Go API | `SEARCH_HTTP_ADDR`、`SEARCH_WEB_DIR` | `127.0.0.1:8080`、`frontend/dist` |
| Go API | `SEARCH_HTTP_READ_HEADER_TIMEOUT`、`SEARCH_HTTP_WRITE_TIMEOUT` | `5s`、`4m` |
| Go API | `SEARCH_HTTP_IDLE_TIMEOUT`、`SEARCH_HTTP_SHUTDOWN_TIMEOUT` | `1m`、`5s` |
| Elasticsearch | `SEARCH_ES_URL`、`SEARCH_ES_TIMEOUT` | `http://127.0.0.1:9201`、`35s` |
| Elasticsearch | `SEARCH_INDEX_PREFIX`、`SEARCH_ES_SHARDS`、`SEARCH_ES_REPLICAS` | `natsusaka-search`、`1`、`0` |
| 向量 | `SEARCH_EMBEDDING_URL`、`SEARCH_EMBEDDING_TIMEOUT` | `http://127.0.0.1:11435`、`3m` |
| 向量 | `SEARCH_EMBEDDING_MODEL`、`SEARCH_EMBEDDING_DIMS` | `qwen3-embedding:0.6b`、`1024` |
| 向量 | `SEARCH_EMBEDDING_QUERY_INSTRUCTION` | Qwen3 查詢前綴，全文見 `.env.example` |
| 匯入 | `SEARCH_IMPORT_SOURCE`、`SEARCH_IMPORT_BASE_URL` | `../Natsusaka-blog`、`https://natsusaka.dev` |
| 匯入 | `SEARCH_IMPORT_STRATEGY`、`SEARCH_IMPORT_MAX_CHARS` | `section`、`950` |
| 匯入 | `SEARCH_IMPORT_BATCH_SIZE`、`SEARCH_IMPORT_DOCUMENT_BATCH_SIZE` | `8`、`1` |
| BM25 | `SEARCH_BM25_K1`、`SEARCH_BM25_B` | `1.2`、`0.75` |
| BM25 | `SEARCH_BM25_TITLE_BOOST`、`SEARCH_BM25_SECTION_BOOST` | `3`、`2` |
| BM25 | `SEARCH_BM25_TAGS_BOOST`、`SEARCH_BM25_CONTENT_BOOST` | `2`、`1` |
| BM25 | `SEARCH_BM25_TIE_BREAKER`、`SEARCH_RESULT_SIZE` | `0.15`、`10` |
| kNN | `SEARCH_KNN_MIN_CANDIDATES`、`SEARCH_KNN_CANDIDATE_MULTIPLIER` | `50`、`4` |
| RRF | `SEARCH_RRF_WINDOW`、`SEARCH_RRF_RANK_CONSTANT` | `8`、`60` |

- 改 API 或排序設定後重啟 Go。改切塊、索引層 BM25 的 `k1` / `b`、模型或維度後，重跑對應的匯入命令。匯入與查詢要使用相同模型和維度。
- 若調整 ES 或向量服務的 port，同時設定 Go 使用的對應 URL。若調整 Go API 的 port，Vite 開發模式可用 shell 的 `VITE_API_TARGET` 指向新位址。
- 可用 `make test` 執行 Go 測試，`make build` 檢查前端型別並打包。完成後可用 `make es-down` 停止 ES 和向量服務容器，有開 Kibana 時改用 `make kibana-down` 一起停止，原生向量服務則在它的終端機按 Ctrl+C。索引資料保留在 Docker volume，模型保留在 `.runtime/models`。
