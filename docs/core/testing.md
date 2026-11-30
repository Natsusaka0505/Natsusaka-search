---
topic: testing
status: evolving
last-verified: 2026-11-30
related-code:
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
> - 後端：`make test`（`go test ./...`），3 個套件共 6 個測試函式，只用標準函式庫 `testing` 與 `httptest`。
> - 前端：沒有測試框架；`npm run build` 的 `tsc --noEmit`（strict）是唯一自動檢查。
> - 待確認 1 項：本機 go1.22.12 產出的測試執行檔被 macOS dyld 拒絕，`make test` 目前無法通過（見 §2.4）。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- 單元測試涵蓋「容易出錯又不需外部服務」的純邏輯：切塊、RRF、alias 首次發布。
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

### 2.2 既有測試

| 套件 | 測試 | 驗證什麼 |
| --- | --- | --- |
| `corpus` | `TestSectionChunkingPreservesHeadingHierarchy` | 標題路徑、程式碼保留、document 策略 |
| `corpus` | `TestMetadataOnlyWorkAndHiddenPost` | description 代替正文、作品列表 URL、`isShow: false` |
| `corpus` | `TestLargeBlockRespectsUnicodeLimit` | 長中文段落依 rune 上限切開 |
| `es` | `TestPublishAcceptsMissingOldAliasOnFirstImport` | 首次發布 404 容忍、add 失敗要報錯 |
| `search` | `TestFuseUsesRankAndAddsBothContributions` | RRF 公式、缺席貢獻 0 |
| `search` | `TestFuseBreaksTiesByChunkID` | 同分以 `chunk_id` 排序 |

- 測試與被測程式放在同一套件（white-box），可直接測未匯出函式（`splitMarkdown`、`parse`、`pack`）。
- 需要 ES 回應時用 `httptest.NewServer` 模擬，不連真的 ES。
- 多案例用 table-driven + `t.Run`。

### 2.3 缺口

- `internal/search/http.go`：參數驗證、錯誤對應、`vector_status` 判斷沒有測試。
- `internal/embedding`：回應檢查（筆數、維度、零向量）沒有測試。
- `internal/config`：環境變數驗證沒有測試。
- `cmd/import`：匯入失敗時不發布 alias 的流程沒有測試。
- 前端：沒有任何元件或 E2E 測試。
- 沒有 CI，也沒有 linter 設定（golangci-lint、ESLint、Prettier 皆無）。

### 2.4 待確認：本機 Go 工具鏈

- 2026-11-30 在 Darwin 27.2 執行 `go test ./...`（go1.22.12）：`internal/es`、`internal/search` 的測試執行檔被 dyld 中止；
  `internal/corpus` 顯示 `ok (cached)`（沿用先前的快取結果）。

  ```text
  dyld[46478]: missing LC_UUID load command
  signal: abort trap
  FAIL natsusaka-search/internal/es
  ```

- `go run ./cmd/import` 也出現同樣錯誤；以 go1.24.4 建置的 `bin/natsusaka-search` 可正常啟動。
- 待確認：升級本機 Go 或 `go.mod` 的 `go` 版本後，重跑 `make test` 並更新本節。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| 切塊測試 | `backend/internal/corpus/corpus_test.go:9` |
| frontmatter / URL 測試 | `backend/internal/corpus/corpus_test.go:27` |
| rune 上限測試 | `backend/internal/corpus/corpus_test.go:44` |
| alias 發布測試 | `backend/internal/es/index_test.go:10` |
| RRF 測試 | `backend/internal/search/rank_test.go:10` |
| RRF 同分測試 | `backend/internal/search/rank_test.go:27` |
| `make test` | `Makefile:40` |
| 前端 build（含 tsc） | `frontend/package.json:8` |

## 4. 不變式

1. `make test` 全部通過。
2. `npm --prefix frontend run build` 通過（`tsc --noEmit` strict 無錯誤）。
3. 單元測試不連線真實的 ES 或 embedding 服務；需要時用 `httptest`。
4. 修改 `corpus` 的切塊規則或 `search.Fuse` 時，同步新增或修改對應測試。

## 5. 延伸閱讀

- 相關 core：[tech-stack](./tech-stack.md)、[deployment](./deployment.md)、[data-model](./data-model.md)、[search-ranking](./search-ranking.md)
