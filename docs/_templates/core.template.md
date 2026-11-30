---
topic: <topic-slug>
status: stable | evolving
last-verified: YYYY-MM-DD
related-code:
  - <這份 core 描述的檔案或資料夾路徑>
related-core:
  - docs/core/<x>.md
---

# <主題>

> **摘要**
>
> - 範圍：<涵蓋什麼、不涵蓋什麼>
> - 最重要的規則：<1–2 條>

寫法見 [`writing-guide.md`](../_templates/writing-guide.md) §1、§3。

## 1. 概念與職責

這塊系統解決什麼問題、邊界在哪、不負責什麼。

## 2. 規格 / 合約

Schema、命名規則、URL 格式、設定值等 feature 必須遵守的規則。用表格或條列呈現，方便搜尋。

## 3. 既有實作位置

| 用途 | 檔案 / 函式 |
| --- | --- |
| <說明> | `path/to/file:<line>` |

## 4. 不變式

絕對不能違反的規則，寫成可機械判斷的句子；`/feature-review` 以此檢核。

1. <例：不可使用 TypeScript（`.ts` / `.tsx`）>

## 5. 延伸閱讀

- 相關 core：`docs/core/<x>.md`
- 相關 ADR：`docs/adr/NNNN-<slug>.md`
- 外部資源：<URL>
