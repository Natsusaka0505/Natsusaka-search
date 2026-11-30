---
feature: <slug>
doc: instruction
owner: <負責人>
created: YYYY-MM-DD
updated: YYYY-MM-DD
---

# <Feature 名稱> — 原始需求

保存需求方的**原文**，是 sa / sd / test / task 的追溯起點。§1 寫入後**不改寫**；之後的釐清與變更一律追加到 §3、§4。

## 1. 原始需求

- **來源**：<對話 / issue / PR 連結>
- **提出日期**：YYYY-MM-DD

<!-- markdownlint-disable -->

> <需求原文，逐字保留，不潤飾、不翻譯、不摘要>

<!-- markdownlint-enable -->

## 2. 參考資料

| 資料 | 位置 | 說明 |
| --- | --- | --- |
| <名稱> | `assets/reference/<file>` 或外部 URL | <用途> |

沒有參考資料就刪掉範例列，寫「（無）」。

## 3. 釐清紀錄

撰寫 SA / SD 時向需求方確認的問答，依時間追加（最新在下）。回答超過一句時，表格寫重點，全文寫在表格下方的 `### YYYY-MM-DD <問題>` 卡片。

| 日期 | 問題 | 回答 | 影響 |
| --- | --- | --- | --- |
| YYYY-MM-DD | <問題> | <回答重點> | <sa FR-n / Q-n 等> |

## 4. 需求變更

§1 之後的範圍變動，依時間追加（最新在下）。

| 日期 | 變更內容 | 原因 | 影響 |
| --- | --- | --- | --- |
| YYYY-MM-DD | <內容> | <原因> | <受影響的 FR / TC / T> |
