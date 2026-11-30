---
feature: <slug>
doc: task
status: draft
owner: <負責人>
created: YYYY-MM-DD
updated: YYYY-MM-DD
---

# <Feature 名稱> — 任務與進度

`status` 流程：`draft` → `in-review` → `approved`（只有使用者能設）→ `in-progress` → `implemented`（只由 `/feature-close` 設）；停用為 `deprecated`。寫法見 [`writing-guide.md`](../../_templates/writing-guide.md) §1、§2.4。

## 1. 進度總覽

| 階段 | 狀態 | 備註 |
| --- | --- | --- |
| 文件（instruction / sa / sd / test） | todo / doing / done | |
| 實作 | todo | |
| 測試 | todo | |
| 收尾（`/feature-close`） | todo | |

## 2. 任務清單

- 依相依順序排列；一個任務大約一個 commit。
- 狀態：`todo` / `doing` / `done` / `blocked` / `dropped`
- 負責：`你` / `claude` / `codex` / `gemini` 或人名；未認領填 `—`。開始做之前先認領。

| ID | 任務 | 對應 | 相依 | 負責 | 狀態 |
| --- | --- | --- | --- | --- | --- |
| T-1 | <動作> | FR-1 / TC-1 | — | — | todo |
| T-n | 執行 test.md 驗收 | test §4 | <前面的任務> | — | todo |
| T-n | 執行 `/feature-close`（回寫 core、確認 ADR） | sd §8 | <上一個任務> | — | todo |

## 3. Blockers

| 任務 | 原因 | 對應問題 |
| --- | --- | --- |
| T-n | <原因> | Q-n（sa.md / sd.md） |

## 4. 進度日誌

最新的在上；每筆開頭標 `[工具]`；最近 10 筆展開，更早的收進 `<details>`。

- YYYY-MM-DD [<工具>] 建立 feature 文件
