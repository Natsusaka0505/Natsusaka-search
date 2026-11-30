---
name: feature-review
description: 唯讀審查 docs/features/<slug>/ 的 feature 文件，檢查結構、core 引用、不變式、FR→TC→T 追溯、細節完整性與可實作性，輸出 Critical / Warning / Suggestion 報告與開工 plan。用於 feature 文件寫完、實作前，或文件改版後。建議用撰寫者以外的工具或模型執行。輸入 slug，例如「feature-review photo-map」。
---

# Feature Review

**唯讀**：只用 Read / Grep / Glob 與 markdownlint，不改任何檔案；報告與 plan 只回在對話。

專案：natsusaka-search，以 Go 1.22、React 19 + TypeScript + Vite 與 Elasticsearch 9 搜尋 Natsusaka Blog，並逐筆追查 BM25、kNN（llama.cpp + Qwen3 Embedding）與 Go 端 RRF 評分的本機實驗專案

## 寫審分離

看 `task.md` 進度日誌的 `[工具]` 標記。撰寫者和自己是同一個工具或模型時，在報告開頭提醒使用者：可以換另一個工具再審一次。

## 流程

1. **載入**：slug 不存在 → Glob `docs/features/*/` 列出可選的 feature，請使用者確認。存在 → Read 五份文件（含 `sd-*.md`），Glob `assets/**`。
2. **對照基準**：Read `docs/_templates/feature/*.template.md`、`docs/_templates/writing-guide.md`、`docs/core/README.md`，以及 `sd.md` §0 引用的每份 core 的 §2 規格與 §4 不變式。
3. **逐項檢查**：見下表。
4. **lint**：`npx markdownlint-cli2 "docs/features/<slug>/*.md"`。
5. **輸出**：報告加 plan。

## 檢查項目

| # | 項目 | 嚴重度 |
| --- | --- | --- |
| 1 | 結構 | 缺檔、缺 frontmatter 必填欄位、缺 sd §0 → Critical |
| 2 | 追溯 | must FR 斷鏈、引用不存在的 ID → Critical；其餘斷鏈 → Warning |
| 3 | Core 引用 | §0 路徑不存在 → Critical；漏引 → Warning |
| 4 | 不變式 | 違反 → Critical |
| 5 | 細節完整性 | must FR 沒有驗收條件 → Critical；其餘 → Warning |
| 6 | 可實作性 | Warning |
| 7 | Core delta | Warning |
| 8 | 決策 | Warning |
| 9 | 寫作規範 | lint 錯誤 → Warning；其餘 → Suggestion |

- **1 結構**：五份檔都在；各自有 `feature` / `doc` / `updated`，task.md 另有 `status` / `owner` / `created`；章節對齊模板；`assets/` 三個子資料夾都在；`instruction.md` §2 列到的檔案真的存在；assets 單檔小於 500 KB、檔名 ASCII。
- **2 追溯**：instruction §1 每段原文 → FR 或非目標；每條 must / should FR → sd 設計點；每條 FR / NFR → TC；每個 TC → 任務；文件中引用的 ID 都存在。
- **3 Core 引用**：§0 每個路徑都 Read 確認存在；文件提到的概念對得上 core 索引的主題、卻沒列在 §0 → 漏引。
- **4 不變式**：設計違反 core §4，或違反下方的專案硬規則。
- **5 細節完整性**：must FR 有驗收條件、沒有模糊詞、有邊界；NFR 有數字門檻與量測方法。
- **6 可實作性**：sd 提到的既有檔案與函式，用 Grep / Read 抽查是否真的存在；設計具體到能直接開工。
- **7 Core delta**：§0 標「是」的 core 在 §8 都有區塊；delta 指向的節在 core 中存在。
- **8 決策**：重大取捨有理由；影響其他 feature 的有標「需 ADR」。
- **9 寫作規範**：markdownlint 結果、開頭摘要、表格長句、超過 150 行的節。

### 專案硬規則

1. 只有 `backend/internal/es` 發出 Elasticsearch HTTP 請求；只有 `backend/internal/embedding` 發出 embedding 服務請求。
2. RRF 由 `backend/internal/search.Fuse` 計算，ES 查詢不使用 `rrf` retriever。
3. Go 程式只在 `backend/internal/config` 讀環境變數（`os.Getenv`）。
4. 後端 HTTP 只用標準函式庫 `net/http`，`go.mod` 不加 HTTP 框架或 ES client；前端 `dependencies` 只有 `react`、`react-dom`。
5. 匯入只寫入新建立的實體索引；所有 Bulk 成功且 `_refresh` 完成後，才以單一 `/_aliases` 請求切換 alias。
6. ES mapping 為 `dynamic: strict`；`corpus.Chunk` 新增 JSON 欄位時，同一變更內在 `es.CreateIndex` 加上 mapping。
7. `chunk_id` 格式 `<kind>/<locale>/<slug>/<NNNN>`，同來源同旗標重跑結果相同；ES `_id` 等於 `chunk_id`。
8. 新增或修改 API 端點、參數、回應欄位時，同一變更內同步 `backend/api/openapi.yaml` 與 `frontend/src/api.ts`。
9. API 錯誤回應 body 只有 `{"error": string}`，訊息為繁體中文，不含上游錯誤細節。
10. 前端元件不直接呼叫 `fetch`（一律經 `frontend/src/api.ts` 的 `getAPI`），不使用 `dangerouslySetInnerHTML`。

細節與其他不變式見 `docs/core/*.md` §4。

## 輸出格式

```markdown
## 審查報告：<slug>

撰寫：<撰寫工具> → 審查：<審查工具>

### Critical（必須修）
- <問題> — <檔案> §<n>

### Warning（建議修）
- <問題> — <檔案> §<n>

### Suggestion（可選）
- <問題>

## Plan

### 1. 先決（blocker）
1. <動作> — (<來源>)

### 2. 設計補強
### 3. 實作前置
### 4. 驗證準備
```

- 全部通過 → 「可以開工：請把 task.md 的 `status` 改成 `approved`」。
- 有 Critical → 指出要交給哪個角色修（feature-sa / feature-sd / feature-test / feature-task）。
- 文字用繁體中文。
