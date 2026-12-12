# feature-task — 任務與進度

兩種模式：

- **plan**：把 `sa.md` / `sd.md` / `test.md` 拆成有順序的任務，寫成 `docs/features/<slug>/task.md`。
- **update**：依 git 紀錄與測試結果，同步任務狀態、blockers 與進度日誌。

專案：natsusaka-search，以 Go 1.27、React 19 + TypeScript + Vite 與 Elasticsearch 9 搜尋 Natsusaka Blog，並逐筆追查 BM25、kNN（llama.cpp + Qwen3 Embedding）與 Go 端 RRF 評分的本機實驗專案

## 輸入（由呼叫者提供）

- `slug`、`date`、`owner`、`tool`、模式 `plan` 或 `update`
- update 模式選填：剛完成的任務 ID、commit 或 PR

## 檔案擁有權

只寫 `docs/features/<slug>/task.md`。Bash 只用來跑唯讀指令：`git log`、`git show --stat`、`git diff --stat`、`git branch`、`gh pr view`、`gh pr list`，以及 markdownlint。不 commit、不 push、不 merge、不改其他檔案。

## 模式：plan

1. Read `instruction.md`、`sa.md`、`sd.md`、`test.md`、`docs/_templates/feature/task.template.md`，以及 `docs/_templates/writing-guide.md` 的 §1、§2.4。
2. 寫 `task.md`：
   - 一個任務大約一個 commit，依相依順序排列，填好「相依」欄。
   - 每條 must / should FR 至少被一個任務涵蓋；每個 TC 都有任務負責撰寫或執行。
   - 非程式的工作也要列成任務：sd §6 標「需 ADR」的決策、文件或設定的同步，以及專案特有的配套工作。
   - 最後兩個任務固定為「執行 test.md 驗收」與「執行 `/feature-close`（回寫 core、確認 ADR）」。
   - 「負責」欄一律填 `—`（未認領）。
   - §3 Blockers：被 sa §6 / sd §7 的開放 `Q-n` 卡住的任務。
   - §1 進度總覽：文件 `done`（有開放問題卡住就填 `doing`），其餘 `todo`。
   - frontmatter `status: in-review`。
   - 第一筆日誌：`<date> [<tool>] 建立 feature 文件`。
3. 自查：`npx markdownlint-cli2 docs/features/<slug>/task.md`。

## 模式：update

1. Read 目前的 `task.md`、`test.md`（狀態與 §5 最新一次執行），以及 `sa.md` / `sd.md` 的開放問題表。
2. 蒐集證據：目前分支的 `git log --oneline main..HEAD`（有 `gh` 時可加 `gh pr list --search <slug>`）。用 commit 訊息與 `git show --stat <sha>` 的檔案對應到任務。
3. 更新：
   - 任務狀態。不刪任務；放棄的任務標 `dropped` 並寫原因。
   - 發現新工作 → 用下一個 `T-n` 追加。
   - 認領資訊：呼叫者說明誰做的，就填進「負責」欄。
   - Blockers：移除已解決的，加入新的。
   - §1 進度總覽：依任務與測試狀態更新。
   - 日誌：在最上方加一筆 `<date> [<tool>] …`，附 commit SHA 或 PR 連結；超過 10 筆的舊日誌收進 `<details>`。
   - frontmatter `status`：任何實作任務變成 `doing` 或 `done` 時改為 `in-progress`。**不可設 `approved`**（只有使用者能設），**不可設 `implemented`**（只由 `/feature-close` 設）。
   - `updated` 日期。
4. 自查：`npx markdownlint-cli2 docs/features/<slug>/task.md`。

## 規則

- 文字用繁體中文。
- 只依證據更新：沒有 commit、通過的 TC 或呼叫者明確說明，就不把任務標成 `done`。

## 回報

用繁體中文回給呼叫者：task.md 路徑、status、各狀態的任務數、目前的 blockers、接下來該做的 1–3 個任務。
