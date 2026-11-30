# core/ — 系統現況

> **摘要**
>
> - natsusaka-search 系統現況的唯一來源（single source of truth）。
> - feature 寫 SA / SD 前先讀這裡，並在 `sd.md` §0 列出引用了哪些 core。
> - core 的變更透過 `/feature-close` 依 feature 的 `sd.md` §8 回寫。

## 何時讀哪份

| 正在做 | 先讀 |
| --- | --- |
| 新增或升級依賴 | `tech-stack.md` |
| 新增套件、元件或改資料流 | `architecture.md` |
| 改來源讀取、frontmatter、切塊 | `data-model.md` |
| 改 mapping、analyzer、同義詞、匯入流程 | `indexing.md` |
| 改查詢 DSL、kNN、RRF、摘錄 | `search-ranking.md` |
| 新增或修改 API 端點、參數、錯誤 | `api.md`、`frontend.md` |
| 改畫面、互動、樣式 | `frontend.md` |
| 改環境變數、port、Compose、Makefile | `deployment.md` |
| 新增測試或驗證方式 | `testing.md` |

## 索引

| 檔案 | 主題 | status |
| --- | --- | --- |
| [`tech-stack.md`](./tech-stack.md) | 技術棧 | evolving |
| [`architecture.md`](./architecture.md) | 架構 | stable |
| [`data-model.md`](./data-model.md) | 資料模型：來源與 chunk | stable |
| [`indexing.md`](./indexing.md) | 索引：mapping 與 alias | stable |
| [`search-ranking.md`](./search-ranking.md) | 檢索與排名 | stable |
| [`api.md`](./api.md) | HTTP API | stable |
| [`frontend.md`](./frontend.md) | 前端 | stable |
| [`deployment.md`](./deployment.md) | 執行環境與部署 | stable |
| [`testing.md`](./testing.md) | 測試 | evolving |

## 維護原則

1. **規格優先、敘事其次**：每份 core 都是「規定」不是「導覽」，表格與條列為主。
2. **指向程式碼**：§3 列出實作位置；frontmatter 的 `related-code` 列出對應路徑，`/feature-close` 用它找出受影響的 core。
3. **不變式可機械判斷**：§4 是 `/feature-review` 的檢核依據。
4. **變更走 `/feature-close`**：依 feature 的 `sd.md` §8 delta 回寫，並更新 `last-verified`。
5. **新增主題**：用 [`_templates/core.template.md`](../_templates/core.template.md)，並回頭更新本檔的兩張表。
