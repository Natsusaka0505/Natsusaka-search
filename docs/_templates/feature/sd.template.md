---
feature: <slug>
doc: sd
updated: YYYY-MM-DD
---

# <Feature 名稱> — SD（系統設計）

> **摘要**
>
> - 做法：<一句話>
> - 影響範圍：新增 <n> / 修改 <n> / 刪除 <n> 個檔案
> - Core 變更：<無 / 檔名>；需 ADR：<無 / D-n>

回答「怎麼做」；每個設計點標出對應的 FR / NFR（見 [`sa.md`](./sa.md)）。引用 core 不重述背景，只寫「怎麼使用或變更」。寫法見 [`writing-guide.md`](../../_templates/writing-guide.md) §1、§2.2。

## 0. Core 引用清單

| Core 檔 | 用途 | 是否變更 core |
| --- | --- | --- |
| `docs/core/<x>.md` | <如何使用> | 否 / 是（見 §8） |

## 1. 架構與模組關係

<模組分工、與既有程式的整合點；可內嵌 mermaid>

| 檔案 | 動作 | 對應 |
| --- | --- | --- |
| `<path>` | 新增 / 修改 / 刪除 | FR-1 |

- `<path>`：<這個檔案做什麼、為什麼這樣改>

## 2. 資料模型

<schema 或資料結構的變更；超過 150 行拆成 `sd-data-model.md`>

## 3. 介面

<函式簽名、元件 props、API route、CLI 參數；超過 3 個 endpoint 拆成 `sd-api.md`>

## 4. UI / UX

<畫面、互動、響應式、主題；參考圖放 `assets/reference/`；不涉及 UI 就寫「不適用」>

## 5. 部署影響

- **環境變數 / 設定**：<無 / 新增哪些>
- **基礎設施**：<無 / 變更>
- **外部服務**：<無 / 變更>
- **Rollback**：<怎麼快速回退>

## 6. 決策紀錄

| ID | 決策 | 替代方案 | ADR |
| --- | --- | --- | --- |
| D-1 | 採用 X | Y / Z | — / 需 ADR / `docs/adr/NNNN-<slug>.md` |

- **D-1**：<為什麼選 X 不選 Y / Z>

影響其他 feature 的決策屬於 ADR 級別，在 ADR 欄標「需 ADR」。

## 7. 開放問題

編號接續 `sa.md` §6。

| ID | 問題 | 影響 | 狀態 |
| --- | --- | --- | --- |
| Q-n | <未決事項> | sd §n | open / resolved |

## 8. Core 變更（delta）

`/feature-close` 依本節回寫 core。§0 標「是」的每份 core 各一個區塊；動詞只用 `ADDED` / `MODIFIED` / `REMOVED`。沒有 core 變更就寫「無」。

### docs/core/<x>.md

- MODIFIED §<n>：<改成什麼>
- ADDED §<n>：<新增什麼>
