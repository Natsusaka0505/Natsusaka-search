---
name: feature-close
description: feature 實作完成後的收尾：依 sd.md §8 delta 並對照實際的程式變更回寫 docs/core/，更新 last-verified 與 core 索引，確認該建的 ADR 都已建立，最後把 task.md 標為 implemented。用於 feature 的實作與測試都完成時。輸入 slug，例如「feature-close photo-map」。
---

# Feature Close

把 feature 的成果回寫到 `docs/core/`，讓 core 維持「系統現況」。**寫入 core 前一定先給使用者看修改內容並確認。**

專案：natsusaka-search，以 Go 1.27、React 19 + TypeScript + Vite 與 Elasticsearch 9 搜尋 Natsusaka Blog，並逐筆追查 BM25、kNN（llama.cpp + Qwen3 Embedding）與 Go 端 RRF 評分的本機實驗專案

## 可以改的檔案

- `docs/core/*.md`、`docs/core/README.md`
- `docs/adr/`（使用者同意建立 ADR 時）
- 該 feature 的 `task.md`

不改程式碼，也不改其他 feature 的文件。

## 1. 前置檢查

1. Read `task.md`、`test.md`：
   - 除了收尾任務之外，非 `dropped` 的任務都是 `done`？
   - test.md §4 驗收條件都勾選、must FR 的 TC 都是 `pass`？
   - 沒有的話列出未完成的項目，問使用者要中止還是照樣收尾；照樣收尾就在日誌註明。
2. 確認分支：目前在 `feature/<slug>`，或該 feature 已合併到 `main`。

## 2. 讀設計與實際變更

1. Read `sd.md`（含 `sd-*.md`）的 §0、§6、§8。
2. 取得實際變更的檔案：
   - 還沒合併：`git diff --name-only main...HEAD`
   - 已經合併：`git log --oneline --grep "<slug>"` 找出該 feature 的 commit 範圍；找不到就請使用者提供範圍。

## 3. 找出受影響的 core

1. **已宣告**：§8 delta 列到的 core。
2. **路徑偵測**：Read 每份 core frontmatter 的 `related-code`，和實際變更的檔案交叉比對。有交集、但 §8 沒列到的 core → 列為「未宣告的影響」。

## 4. 擬定修改

逐份 core：

- **以實際程式為準**：delta 和程式不一致時照程式寫，並在回報中說明差異。
- `ADDED` → 附加到指定的節；`MODIFIED` → 取代指定內容；`REMOVED` → 刪除（移除不變式時寫明原因）。
- `ADDED（新檔）` → 用 `docs/_templates/core.template.md` 建新的 core，並更新 `docs/core/README.md` 的「何時讀哪份」與「索引」兩張表。
- 同步更新 §3 實作位置的路徑與行號。
- frontmatter：`last-verified` 改成今天；`related-code` 補上新路徑。

## 5. 確認後寫入

1. 給使用者看：每份 core 的修改摘要與 diff；「未宣告的影響」逐項問要不要改。
2. 使用者確認後才寫入。

## 6. ADR

`sd.md` §6 標「需 ADR」的決策，確認 `docs/adr/` 有對應的檔案且為 `accepted`。缺少的話列出來，問使用者要不要現在建立（取號流程見 `docs/adr/README.md`）。

## 7. 更新 task.md

- 收尾任務標 `done`；§1 的「收尾」改成 `done`。
- frontmatter `status: implemented`、`updated` 改成今天。
- 日誌最上方加一筆：`<date> [<tool>] feature-close：回寫 <core 清單>`。

## 8. 自查與回報

1. `npx markdownlint-cli2` 跑過改動的檔案，並確認相對連結都存在。
2. 回報：
   - 改了哪些 core，各改了什麼
   - 未宣告的影響如何處理
   - delta 與實際程式的差異
   - ADR 狀態
   - task.md 的最終狀態

## 注意事項

- feature 資料夾不搬移；用 `status` 區分已完成的 feature。
- 文字用繁體中文。
