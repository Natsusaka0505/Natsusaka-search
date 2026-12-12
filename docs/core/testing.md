---
topic: testing
status: evolving
last-verified: 2026-12-12
related-code:
  - backend/internal/config/config_test.go
  - backend/internal/corpus/corpus_test.go
  - backend/internal/es/index_test.go
  - backend/internal/search/rank_test.go
  - Makefile
  - frontend/package.json
  - frontend/tsconfig.json
related-core:
  - docs/core/tech-stack.md
  - docs/core/deployment.md
---

# 測試

> **摘要**
>
> - 範圍：自動測試、型別檢查、手動驗證方式與目前的缺口。
> - 後端：`make test`（`go test ./...`），4 個套件共 10 個測試函式，只用標準函式庫 `testing` 與 `httptest`。
> - 前端：沒有測試框架；`npm run build` 的 `tsc --noEmit`（strict）是唯一自動檢查。
> - `make test` 與直接執行 `go test` 相同，不需要額外的連結旗標（舊版的 `LC_UUID` 問題見 §2.4）。
> - 開放問題：無。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- 單元測試涵蓋「容易出錯又不需外部服務」的純邏輯：設定載入、切塊、RRF、alias 首次發布。
- 不需要 ES 或 embedding 服務就能跑完全部自動測試。
- 端到端行為靠根目錄 `README.md` 的「動手練習」手動驗證。

## 2. 規格 / 合約

### 2.1 指令

| 層級 | 指令 | 需要的服務 |
| --- | --- | --- |
| Go 單元測試 | `make test` | 無 |
| 前端型別檢查 | `npm --prefix frontend run build` | 無 |
| 匯入預覽 | `make import ARGS="--dry-run"` | 無（需 blog checkout） |
| 手動 API | Swagger UI `/docs/` | ES、API |
| 手動 UI | `make web` 後開 5173 | ES、API（向量需 embedding） |

- go1.27.5 在 macOS 上直接執行 `go test` 不需要額外旗標；舊版的連結問題見 §2.4。

### 2.2 既有測試

| 套件 | 測試 | 驗證什麼 |
| --- | --- | --- |
| `config` | `TestLoadDotenvAndProcessOverrides` | shell 環境變數覆寫 `.env`、`.env` 相對路徑以專案根目錄解析、型別轉換 |
| `config` | `TestLoadWithoutDotenvPreservesDefaultsAndShellPath` | 沒有 `.env` 時用內建預設；shell 給的相對路徑原樣保留 |
| `config` | `TestLoadRejectsInvalidSetting` | 無效值（`SEARCH_BM25_B=NaN`）的錯誤訊息帶變數名稱 |
| `config` | `TestFindProjectFromBackend` | 從 `backend/` 底下往上找到專案根目錄 |
| `corpus` | `TestSectionChunkingPreservesHeadingHierarchy` | 標題路徑、程式碼保留、document 策略 |
| `corpus` | `TestMetadataOnlyWorkAndHiddenPost` | description 代替正文、作品列表 URL、`isShow: false` |
| `corpus` | `TestLargeBlockRespectsUnicodeLimit` | 長中文段落依 rune 上限切開 |
| `es` | `TestPublishAcceptsMissingOldAliasOnFirstImport` | 首次發布 404 容忍、add 失敗要報錯 |
| `search` | `TestFuseUsesRankAndAddsBothContributions` | RRF 公式、缺席貢獻 0 |
| `search` | `TestFuseBreaksTiesByChunkID` | 同分以 `chunk_id` 排序 |

- 測試與被測程式放在同一套件（white-box），可直接測未匯出函式（`load`、`findProject`、`splitMarkdown`、`parse`、`pack`）。
- `config` 測試在 `t.TempDir()` 寫入測試用 `.env`，並以函式模擬 shell 環境變數，不讀真正的環境。
- 需要 ES 回應時用 `httptest.NewServer` 模擬，不連真的 ES。
- 多案例用 table-driven + `t.Run`。

### 2.3 缺口

- `internal/search/http.go`：參數驗證、錯誤對應、`vector_status` 判斷沒有測試。
- `internal/embedding`：回應檢查（筆數、維度、零向量）沒有測試。
- `internal/config`：只測優先序、路徑解析、一個無效值與專案根目錄搜尋；各變數的範圍檢查（例如 `SEARCH_INDEX_PREFIX` 格式、`SEARCH_EMBEDDING_DIMS` 上限）沒有逐一測試。
- `cmd/import`：匯入失敗時不發布 alias 的流程沒有測試。
- 前端：沒有任何元件或 E2E 測試。
- 沒有 CI，也沒有 linter 設定（golangci-lint、ESLint、Prettier 皆無）。

### 2.4 macOS 連結（舊版 `LC_UUID` 問題）

- 舊版 go1.22.12（Darwin 27.2）預設連結出的執行檔缺少 Mach-O `LC_UUID`，dyld 會拒絕執行：

  ```text
  dyld[46478]: missing LC_UUID load command
  signal: abort trap
  FAIL natsusaka-search/internal/es
  ```

- go1.22.12 時期，`Makefile` 在 Darwin 上以 `GO_LINK_FLAGS` 傳入 `-ldflags=-B=gobuildid`；2026-12-12 升到 go 1.27 後移除。
- 2026-12-12 驗證（go1.27.5，`go.mod` 升到 `go 1.27`、移除連結旗標）：`make test` 與 `go test -count=1 ./...` 四個套件全部 `ok`；`go vet ./...`、`make build`、`make import ARGS=--dry-run` 正常。
- 2026-12-01 驗證（go1.22.12）：`make test` 與 `go test -count=1 -ldflags=-B=gobuildid ./...` 四個套件全部 `ok`，`make import ARGS=--dry-run` 可正常執行；不帶旗標的 `go test ./internal/es` 仍出現上述錯誤。
- go1.27.5 直接使用 `go test`、`go run`、`go build` 不需要 `-ldflags=-B=gobuildid`。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| 設定優先序與路徑測試 | `backend/internal/config/config_test.go:11` |
| 內建預設測試 | `backend/internal/config/config_test.go:42` |
| 無效設定測試 | `backend/internal/config/config_test.go:59` |
| 專案根目錄測試 | `backend/internal/config/config_test.go:68` |
| 切塊測試 | `backend/internal/corpus/corpus_test.go:9` |
| frontmatter / URL 測試 | `backend/internal/corpus/corpus_test.go:27` |
| rune 上限測試 | `backend/internal/corpus/corpus_test.go:44` |
| alias 發布測試 | `backend/internal/es/index_test.go:12` |
| RRF 測試 | `backend/internal/search/rank_test.go:10` |
| RRF 同分測試 | `backend/internal/search/rank_test.go:27` |
| `make test` | `Makefile:46` |
| 前端 build（含 tsc） | `frontend/package.json:8` |

## 4. 不變式

1. `make test` 全部通過。
2. `npm --prefix frontend run build` 通過（`tsc --noEmit` strict 無錯誤）。
3. 單元測試不連線真實的 ES 或 embedding 服務；需要時用 `httptest`。
4. 修改 `corpus` 的切塊規則或 `search.Fuse` 時，同步新增或修改對應測試。

## 5. 延伸閱讀

- 相關 core：[tech-stack](./tech-stack.md)、[deployment](./deployment.md)、[data-model](./data-model.md)、[search-ranking](./search-ranking.md)
