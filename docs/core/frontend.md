---
topic: frontend
status: stable
last-verified: 2026-11-30
related-code:
  - frontend/src/
  - frontend/index.html
  - frontend/vite.config.ts
  - frontend/tsconfig.json
  - frontend/package.json
related-core:
  - docs/core/api.md
  - docs/core/search-ranking.md
  - docs/core/tech-stack.md
---

# 前端

> **摘要**
>
> - 範圍：React 畫面結構、API 呼叫、型別、樣式與 Vite 設定；不含 API 規格（見 [api](./api.md)）。
> - 兩個元件檔：`App.tsx`（對話式搜尋）與 `LabPanel.tsx`（評分明細）；API 呼叫集中在 `api.ts`。
> - UI 文字為繁體中文，`<html lang="zh-Hant">`；樣式為單一 `style.css`。
> - 開放問題：無。

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

- 讓使用者輸入查詢、看每篇最佳片段，並對任一回合打開「評分明細」比對 BM25 / kNN / RRF 與 `_explain`。
- 不負責：任何排名或分數計算（全部由 Go 回傳）、狀態持久化（重新整理即清空）。

## 2. 規格 / 合約

### 2.1 檔案

| 檔案 | 職責 |
| --- | --- |
| `src/main.tsx` | 掛載 `<App />`（StrictMode） |
| `src/App.tsx` | 版面、設定、查詢紀錄、輸入框 |
| `src/LabPanel.tsx` | 評分明細側欄 |
| `src/api.ts` | 型別、標籤、`getAPI`、`params` |
| `src/style.css` | 全部樣式 |

### 2.2 App（搜尋）

- **health**：載入時呼叫 `/api/health`；失敗顯示「Elasticsearch 未連線」與重試按鈕。
- **側欄設定**：內容（kind）、語言（locale）、索引策略（strategy）；顯示目前策略的文件數與 chunk 數。
- **模式切換**：`全文檢索`（keyword）/ `同義詞擴展`（synonym）。
- **送出**：Enter 送出、Shift+Enter 換行；輸入法組字中（`isComposing` 或 `keyCode 229`）不送出。
- **併發**：同一時間只有一個進行中的查詢；新查詢期間停用送出與「新查詢」。
- **查詢紀錄**：每次查詢一個回合，狀態 `pending` / `done` / `error`；「新查詢」清空紀錄。
- **範例查詢**：`Docker image`、`VCS`（synonym）、`看板管理`。
- **結果卡**：名次、類型、語言、標題（新分頁開原文）、章節、摘錄。

### 2.3 LabPanel（評分明細）

- 以觸發回合的查詢呼叫 `/api/lab`；可調整索引策略、每路候選數（1 – 30）、RRF 常數（1 – 1000）後「重跑評分」。
- 顯示：chunk 數、BM25 `k1` / `b`、analyzer 與分詞結果。
- 分頁：`RRF` / `BM25` / `kNN`；`vector_status` 非 `ready` 時只能看 BM25，並顯示對應提示。
- 點選候選 → 以 `data.index.index`（實體索引名）呼叫 `/api/explain`，用樹狀 `<details>` 顯示，前兩層預設展開。
- Esc 或「關閉」關閉側欄。

### 2.4 API 呼叫（`api.ts`）

- 所有請求經 `getAPI<T>(path, signal)`：帶 `Accept: application/json`。
- 網路失敗 → `連不上 Go API。請確認後端已啟動。`；非 2xx → 使用回應的 `error`，沒有則 `API 回應失敗，請查看 Go 終端機。`
- `params()` 只放非空值，空字串的 `kind` / `locale` 不送出。
- 每個請求都用 `AbortController`，元件卸載或參數改變時取消。
- 型別（`Hit`、`Fused`、`IndexInfo`、`LabResult` 等）手寫鏡像 Go 回應，見 [api](./api.md)。

### 2.5 Highlight

- `Excerpt` 以 `/([^]*)/` 切字串，標記內文字包成 `<mark>`，其餘當純文字。
- 不使用 `dangerouslySetInnerHTML`。

### 2.6 樣式

- CSS 變數定義在 `:root`（`--ink`、`--blue`、`--line` 等），固定淺色（`color-scheme: light`）。
- 斷點：`1100px`（評分明細改為堆疊）、`640px`、`365px`。

### 2.7 Vite / TypeScript

| 項目 | 值 |
| --- | --- |
| dev server | `127.0.0.1:5173`，`strictPort` |
| preview | `127.0.0.1:4173`，`strictPort` |
| proxy | `/api`、`/docs`、`/openapi.yaml` |
| proxy 目標 | `VITE_API_TARGET`，預設 `http://127.0.0.1:8080` |
| tsconfig | `strict`、`noEmit`、`jsx: react-jsx` |
| build | `tsc --noEmit && vite build` → `frontend/dist` |

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| Highlight 轉 `<mark>` | `frontend/src/App.tsx:22` `Excerpt` |
| 結果卡 | `frontend/src/App.tsx:29` `ResultCard` |
| 主畫面 | `frontend/src/App.tsx:46` `App` |
| 送出查詢 | `frontend/src/App.tsx:83` `submit` |
| IME 判斷 | `frontend/src/App.tsx:231` |
| 評分明細 | `frontend/src/LabPanel.tsx:71` `LabPanel` |
| 向量狀態提示 | `frontend/src/LabPanel.tsx:11` |
| `_explain` 樹 | `frontend/src/LabPanel.tsx:19` `ExplainTree` |
| API 型別 | `frontend/src/api.ts:1` – `frontend/src/api.ts:64` |
| 標籤文字 | `frontend/src/api.ts:66` – `frontend/src/api.ts:69` |
| fetch 包裝 | `frontend/src/api.ts:71` `getAPI` |
| 查詢字串 | `frontend/src/api.ts:86` `params` |
| proxy | `frontend/vite.config.ts:4` |
| 斷點 | `frontend/src/style.css:284` |

## 4. 不變式

1. 元件不直接呼叫 `fetch`，一律經 `api.ts` 的 `getAPI`。
2. 不使用 `dangerouslySetInnerHTML`。
3. 前端不計算任何分數或排名，只顯示 API 回傳值。
4. 外部連結（`target="_blank"`）一律帶 `rel="noopener noreferrer"`。
5. 送出查詢時檢查 `isComposing` 與 `keyCode 229`，輸入法組字中不送出。
6. `npm --prefix frontend run build`（含 `tsc --noEmit` strict）必須通過。

## 5. 延伸閱讀

- 相關 core：[api](./api.md)、[search-ranking](./search-ranking.md)、[tech-stack](./tech-stack.md)
