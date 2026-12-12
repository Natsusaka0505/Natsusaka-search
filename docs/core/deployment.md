---
topic: deployment
status: stable
last-verified: 2026-12-13
related-code:
  - .env.example
  - backend/internal/config/config.go
  - backend/internal/config/values.go
  - compose.yaml
  - Makefile
  - scripts/fetch-model.sh
  - scripts/start-native-embeddings.sh
  - backend/cmd/api/main.go
  - .gitignore
  - mise.toml
related-core:
  - docs/core/tech-stack.md
  - docs/core/indexing.md
  - docs/core/testing.md
---

# 執行環境與部署

> **摘要**
>
> - 範圍：環境變數、port、Docker Compose、原生 embedding、Makefile 指令、建置產物；只涵蓋本機環境。
> - 所有服務只綁 `127.0.0.1`；ES 停用安全性，不可直接對外開放。
> - Embedding 有兩種跑法：`make up`（Compose CPU）或 `make es` + `make embedding-native`（Apple Silicon）。
> - Kibana 是選用服務（Compose profile `kibana`），只有 `make kibana` 會啟動。
> - 專案沒有 CI、正式環境部署設定或應用程式 Dockerfile。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- 讓開發者在本機一鍵啟動 ES、embedding、API、前端，並重現實驗結果。
- 不負責：雲端部署、TLS、認證、備份。

## 2. 規格 / 合約

### 2.1 環境變數（Go）

API 與匯入 CLI 在啟動時讀取根目錄的 `.env`。優先序為明確提供的旗標或 API 查詢參數、shell 環境變數、`.env`、內建預設。

| 類別 | 變數 | 預設 |
| --- | --- | --- |
| API | `SEARCH_HTTP_ADDR` | `127.0.0.1:8080` |
| API | `SEARCH_WEB_DIR` | `frontend/dist` |
| API | `SEARCH_HTTP_READ_HEADER_TIMEOUT` | `5s` |
| API | `SEARCH_HTTP_WRITE_TIMEOUT` | `4m` |
| API | `SEARCH_HTTP_IDLE_TIMEOUT` | `1m` |
| API | `SEARCH_HTTP_SHUTDOWN_TIMEOUT` | `5s` |
| ES | `SEARCH_ES_URL` | `http://127.0.0.1:9201` |
| ES | `SEARCH_ES_TIMEOUT` | `35s` |
| ES | `SEARCH_INDEX_PREFIX` | `natsusaka-search` |
| ES | `SEARCH_ES_SHARDS` | `1` |
| ES | `SEARCH_ES_REPLICAS` | `0` |
| Embedding | `SEARCH_EMBEDDING_URL` | `http://127.0.0.1:11435` |
| Embedding | `SEARCH_EMBEDDING_MODEL` | `qwen3-embedding:0.6b` |
| Embedding | `SEARCH_EMBEDDING_DIMS` | `1024` |
| Embedding | `SEARCH_EMBEDDING_TIMEOUT` | `3m` |
| Embedding | `SEARCH_EMBEDDING_QUERY_INSTRUCTION` | 見 `.env.example` |
| 匯入 | `SEARCH_IMPORT_SOURCE` | `../Natsusaka-blog` |
| 匯入 | `SEARCH_IMPORT_BASE_URL` | `https://natsusaka.dev` |
| 匯入 | `SEARCH_IMPORT_STRATEGY` | `section` |
| 匯入 | `SEARCH_IMPORT_MAX_CHARS` | `950` |
| 匯入 | `SEARCH_IMPORT_BATCH_SIZE` | `8` |
| 匯入 | `SEARCH_IMPORT_DOCUMENT_BATCH_SIZE` | `1` |
| BM25 | `SEARCH_BM25_K1` | `1.2` |
| BM25 | `SEARCH_BM25_B` | `0.75` |
| BM25 | `SEARCH_BM25_TITLE_BOOST` | `3` |
| BM25 | `SEARCH_BM25_SECTION_BOOST` | `2` |
| BM25 | `SEARCH_BM25_TAGS_BOOST` | `2` |
| BM25 | `SEARCH_BM25_CONTENT_BOOST` | `1` |
| BM25 | `SEARCH_BM25_TIE_BREAKER` | `0.15` |
| BM25 | `SEARCH_RESULT_SIZE` | `10` |
| kNN | `SEARCH_KNN_MIN_CANDIDATES` | `50` |
| kNN | `SEARCH_KNN_CANDIDATE_MULTIPLIER` | `4` |
| RRF | `SEARCH_RRF_WINDOW` | `8` |
| RRF | `SEARCH_RRF_RANK_CONSTANT` | `60` |

- 值會去頭尾空白；空值視為未設定。
- `.env` 與內建預設的相對路徑以專案根目錄為準。Shell 環境變數或旗標提供的相對路徑以執行目錄為準。
- 逾時設定需為正的 Go duration，例如 `5s` 或 `3m`。ES 與向量服務的 URL 會去除結尾 `/`。
- `SEARCH_INDEX_PREFIX`：小寫字母開頭，只含 `[a-z0-9-]`，最長 64。
- `SEARCH_EMBEDDING_DIMS` 為 1–4096 的整數。
- `SEARCH_EMBEDDING_MODEL` 與 `SEARCH_EMBEDDING_DIMS` 在匯入與 API 必須相同，否則 `vector_status = model_mismatch`。

### 2.2 其他環境變數

| 變數 | 讀取者 | 預設 |
| --- | --- | --- |
| `SEARCH_ES_PORT` | `compose.yaml` | `9201` |
| `SEARCH_EMBEDDING_PORT` | compose、Makefile、原生腳本 | `11435` |
| `SEARCH_KIBANA_PORT` | `compose.yaml` | `5601` |
| `VITE_API_TARGET` | `vite.config.ts` | `http://127.0.0.1:8080` |
| `GO` | Makefile | `go` |

- 改了 `SEARCH_ES_PORT` / `SEARCH_EMBEDDING_PORT` 時，也要改對應的 `SEARCH_*_URL`。

### 2.3 Port

| 服務 | 主機位址 | 容器內 |
| --- | --- | --- |
| Elasticsearch | `127.0.0.1:9201` | 9200 |
| Embedding | `127.0.0.1:11435` | 8080 |
| Kibana（選用） | `127.0.0.1:5601` | 5601 |
| Go API | `127.0.0.1:8080` | — |
| Vite dev | `127.0.0.1:5173` | — |
| Vite preview | `127.0.0.1:4173` | — |

### 2.4 Docker Compose

**`es`**

- Elasticsearch 9.5.6，`discovery.type: single-node`，`xpack.security.enabled: "false"`。
- Heap `-Xms1g -Xmx1g`；資料存在 named volume `search-es`。
- healthcheck：`_cluster/health?wait_for_status=yellow`，每 5 秒、最多 24 次。

**`kibana`（選用）**

- Kibana 9.5.6，只在啟用 profile `kibana` 時建立；`make up`、`make es` 不會啟動它。
- 等 `es` 的 healthcheck 通過才啟動，以 `http://es:9200` 連 ES；介面語言固定英文（`I18N_LOCALES`）。
- healthcheck：`/api/status`，啟動緩衝 30 秒，之後每 5 秒、最多 30 次。

**`embeddings`**

- llama.cpp server image（digest 固定），模型目錄 `./.runtime/models` 唯讀掛載。
- 參數：`--embedding --pooling last --ctx-size 16384 --batch-size 16384 --ubatch-size 16384 --parallel 1 --no-warmup`。
- 模型 alias：`qwen3-embedding:0.6b`。

### 2.5 原生 embedding（Apple Silicon）

- 只允許 `Darwin-arm64`，其他平台提示改用 `make up`。
- 下載 llama.cpp `b12859` macos-arm64 到 `.runtime/llama-b12859/`，比對 sha256。
- 以 CPU 執行（`--device none --n-gpu-layers 0 --threads-batch 6`），其他參數同 Compose。

### 2.6 模型下載

- `scripts/fetch-model.sh` 從 Ollama registry blob 下載到 `.runtime/models/qwen3-embedding-0.6b.gguf`（約 639 MB）。
- 已存在且 sha256 相符 → 跳過；下載支援續傳，最多 5 次；最後比對 sha256，不符就刪除暫存檔並失敗。
- `make up` 與 `make embedding-native` 都先執行 `make model`。

### 2.7 Makefile

| 目標 | 動作 |
| --- | --- |
| `up` | 模型 + Compose 全部 + 等 health |
| `es` | 只啟動 ES |
| `kibana` | 啟動 Kibana（連同 ES）並等 health |
| `es-down` | `docker compose --profile es down` |
| `kibana-down` | `docker compose --profile kibana down` |
| `model` | 下載 / 驗證模型 |
| `embedding-native` | 原生 llama.cpp |
| `import` | `go run ./cmd/import $(ARGS)` |
| `compare` | 同上加 `--strategy document` |
| `api` | `go run ./cmd/api` |
| `web` | `npm --prefix frontend run dev` |
| `build` | 前端 build + `bin/natsusaka-search` |
| `test` | `go test ./...` |

- Go 指令都在 `backend/` 執行，並以 `env -u GOROOT` 讓工具鏈自行定位（相容 mise）。
- 根目錄 `mise.toml` 指定 `go = "1.27"`、`node = "26"`；mise 啟用且 `mise trust` 後，`make` 使用的 `go`、`npm` 就是這兩個版本。
- Go 指令不帶額外連結旗標；go1.22.12 時期的 `LC_UUID` 問題見 [testing](./testing.md) §2.4。
- `compose.yaml` 沒有 `es` profile，`es-down` 等同不帶 profile：停 `es`、`embeddings`，不停 Kibana。
- `kibana-down` 啟用 `kibana` profile：停 `es`、`embeddings`、`kibana` 全部。
- 只停 Kibana：`docker compose --profile kibana stop kibana`。
- `make up` 等 embedding `/health` 最多 120 秒。

### 2.8 建置產物與單一 port 模式

- `make build` → `frontend/dist/` 與 `bin/natsusaka-search`。
- 在根目錄執行 `./bin/natsusaka-search`，API 與前端預設都由 8080 提供。
- `SEARCH_WEB_DIR` 沒有 `index.html` 時，`GET /` 只回純文字說明。

### 2.9 不進版控

`.gitignore`：`.env`、`.idea/`、`.DS_Store`、`.runtime/`、`bin/`、`frontend/node_modules/`、`frontend/dist/`。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| 環境變數與驗證 | `backend/internal/config/config.go` `Load` |
| 值的覆寫與型別轉換 | `backend/internal/config/values.go` |
| ES 服務 | `compose.yaml:3` |
| ES port 綁定 | `compose.yaml:10` |
| Kibana 服務 | `compose.yaml:18` |
| Kibana port 綁定 | `compose.yaml:28` |
| Embedding 服務 | `compose.yaml:35` |
| Embedding port 綁定 | `compose.yaml:59` |
| 模型下載與驗證 | `scripts/fetch-model.sh` |
| 原生啟動 | `scripts/start-native-embeddings.sh:30` |
| 指令 | `Makefile` |
| 靜態檔模式 | `backend/cmd/api/main.go:56` `static` |

## 4. 不變式

1. `compose.yaml` 的每個 `ports` 都以 `127.0.0.1:` 開頭。
2. Go API 預設 `SEARCH_HTTP_ADDR` 綁 `127.0.0.1`。
3. Docker image 以固定 tag 或 digest 指定。
4. 模型與 llama.cpp 二進位下載後都比對 sha256。
5. `.runtime/`、`bin/`、`frontend/dist/`、`.env` 不進版控。
6. 新增 Go 環境變數時，同步更新根目錄 `README.md` 的設定表與本檔 §2.1。

## 5. 延伸閱讀

- 相關 core：[tech-stack](./tech-stack.md)、[indexing](./indexing.md)、[testing](./testing.md)
- 操作步驟：根目錄 `README.md` 的「啟動」、「用 Kibana 查看 Elasticsearch」與「動手練習」
