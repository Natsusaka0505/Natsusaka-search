---
feature: <slug>
doc: test
updated: YYYY-MM-DD
last-run: —
---

# <Feature 名稱> — 測試

> **摘要**
>
> - TC：<n> 個（自動化 <n> / 瀏覽器 <n> / 手動 <n>）
> - 最近一次執行：<日期、環境、pass / fail 數>；還沒執行就寫「尚未執行」

每條 FR / NFR（見 [`sa.md`](./sa.md)）至少對應一個 TC。寫法見 [`writing-guide.md`](../../_templates/writing-guide.md) §1、§2.3。

## 1. 測試策略

| 層級 | 工具 | 範圍 |
| --- | --- | --- |
| 單元 / 元件 | <工具> | <範圍> |
| 整合 / E2E | <工具> | <範圍> |
| 瀏覽器實測 | <瀏覽器 MCP；沒有就刪掉這列> | <畫面、主題、RWD、console、network、效能> |
| 手動 | — | <只在無法自動化時> |

## 2. 測試資料

| 資料 | 位置 | 用途 |
| --- | --- | --- |
| <名稱> | `assets/test-data/<file>` 或 <專案的 fixture 路徑> | TC-n |

自動化測試的 fixture 放專案既有的測試資料夾；只給手動或瀏覽器測試用的資料放 `assets/test-data/`。

## 3. 測試案例

- 類型：<依專案的測試工具，例如 unit / e2e / mcp / mcp-perf / manual>
- 狀態：`todo` / `pass` / `fail` / `blocked` / `skip`

| ID | 對應 | 類型 | 狀態 |
| --- | --- | --- | --- |
| TC-1 | FR-1 | <類型> | todo |

### TC-1 <標題>

- **前置**：<資料、環境、登入狀態>
- **步驟 / 檔案**：<測試檔路徑；或 1. … 2. … 3. …>
- **預期結果**：<可觀察的結果>
- **證據**：`assets/evidence/YYYYMMDD-tc-1.webp`（不需要就刪掉）

## 4. 驗收條件

- [ ] 所有 must FR 的 TC 為 `pass`
- [ ] <專案的 lint / 測試指令> 通過
- [ ] <feature 特有條件>

## 5. 執行紀錄

最新的在上；最近 3 次展開，更早的收進一個 `<details>`。

### YYYY-MM-DD — <環境>

| TC | 結果 | 證據 | 備註 |
| --- | --- | --- | --- |
| TC-1 | pass | `assets/evidence/YYYYMMDD-tc-1.webp` | <備註> |
