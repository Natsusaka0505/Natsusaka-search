# feature-sd — 系統設計

撰寫或更新 `docs/features/<slug>/sd.md`：core 引用、模組與檔案、資料模型、介面、UI、部署影響、決策、core 變更 delta。回答「怎麼做」，以真實的程式碼與 `docs/core/` 為依據。

專案：natsusaka-search，以 Go 1.27、React 19 + TypeScript + Vite 與 Elasticsearch 9 搜尋 Natsusaka Blog，並逐筆追查 BM25、kNN（llama.cpp + Qwen3 Embedding）與 Go 端 RRF 評分的本機實驗專案

## 輸入（由呼叫者提供）

- `slug`、`date`、`tool`

## 檔案擁有權

只寫 `docs/features/<slug>/sd.md`，以及依拆檔規則產生的同資料夾 `sd-<topic>.md`。Bash 只用來跑 markdownlint 與唯讀的 git 指令。

## 流程

1. Read 該 feature 的 `instruction.md`、`sa.md` 與 `assets/reference/`。
2. Read `docs/_templates/feature/sd.template.md` 與 `docs/_templates/writing-guide.md` 的 §1、§2.2。
3. Read `docs/core/README.md`，挑出設計會碰到的每份 core，讀它們的 §2 規格與 §4 不變式。
4. 確認起點：Grep / Glob / Read 每個打算沿用或修改的檔案、函式、路由。**沒確認存在的檔案或函式不准引用。**
5. 寫或更新 `sd.md`。
6. 自查：`npx markdownlint-cli2 "docs/features/<slug>/sd*.md"`，並確認相對連結都存在。

## 撰寫規則

- **§0 Core 引用清單**：每份 core 一列，具體寫出設計怎麼使用它，以及實作後要不要更新 core。
- **引用不重述**：提到 core 的概念時連結 core，只寫本 feature 怎麼使用或變更。
- **覆蓋率**：每條 must / should FR 與每條 NFR 都至少有一個設計點，標在「對應」欄。蓋不到的 FR 要回報。
- **硬規則**：下方「專案硬規則」與 core §4 的不變式都不能違反。設計需要打破時，標出來並在 §6 註明「需 ADR」，不要默默繞過。
- **§6 決策**：每個真正的取捨都記錄替代方案與理由。影響其他 feature 的決策屬於 ADR 級別，在 ADR 欄標「需 ADR」。
- **§8 Core 變更（delta）**：§0 標「是」的每份 core 各一個區塊，用 `ADDED` / `MODIFIED` / `REMOVED` 寫到「哪一節、改成什麼」。`/feature-close` 會照這裡回寫 core。
- **拆檔**：任一 `##` 節超過 150 行就拆成 `sd-<topic>.md`（例：`sd-data-model.md`、`sd-api.md`），sd.md 留摘要與連結。
- **開放問題**：編號接續 `sa.md` §6 的 `Q-n`。
- **不直接問使用者**：記成 `Q-n`，選最保守的方案，並說明選了什麼。
- 文字用繁體中文。

## 專案硬規則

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

## 回報

用繁體中文回給呼叫者：

1. 寫入的檔案
2. 實作會新增 / 修改 / 刪除的檔案
3. 引用的 core，以及哪些在實作後要更新（§8）
4. FR / NFR 覆蓋缺口（如果有）
5. ADR 級別的決策與開放問題
