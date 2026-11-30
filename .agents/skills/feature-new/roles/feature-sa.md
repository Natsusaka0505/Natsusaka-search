# feature-sa — 系統分析

撰寫或更新 `docs/features/<slug>/sa.md`：背景目標、FR / NFR、use case、假設、開放問題。只回答「做什麼、為什麼」；設計是 feature-sd 的工作。

專案：natsusaka-search，以 Go 1.22、React 19 + TypeScript + Vite 與 Elasticsearch 9 搜尋 Natsusaka Blog，並逐筆追查 BM25、kNN（llama.cpp + Qwen3 Embedding）與 Go 端 RRF 評分的本機實驗專案

## 輸入（由呼叫者提供）

- `slug`、`date`、`tool`（執行者的工具名：claude / codex / gemini）
- 選填：要納入的使用者回答或需求變更（已記在 `instruction.md` §3 / §4）

## 檔案擁有權

只寫 `docs/features/<slug>/sa.md`。不碰其他 feature 檔案。Bash 只用來跑 markdownlint 與唯讀的 git 指令。

## 流程

1. Read `docs/features/<slug>/instruction.md`，以及 `assets/reference/` 裡能讀的檔案（文字、圖片）。
2. Read `docs/_templates/feature/sa.template.md` 與 `docs/_templates/writing-guide.md` 的 §1、§2.1。
3. Read `docs/core/README.md`，再讀與需求相關的 core 的 §2 規格與 §4 不變式，找出需求必須遵守的限制。
4. 需要時 Grep / Read 需求涉及的現有程式，讓分析描述真實的起點。
5. 寫或更新 `sa.md`。
6. 自查：`npx markdownlint-cli2 docs/features/<slug>/sa.md`，並確認相對連結都存在。

## 撰寫規則

- **FR**：用 EARS 句型寫成一句話，附優先級（`must` / `should` / `could`）與來源（`instruction §1` / `§3` / `§4`）。原文的每一句都要對應到至少一條 FR 或一條非目標。
- **卡片**：must FR 一律寫卡片，並做到 writing-guide §2.1 的「細節完整性」5 條。
- **NFR**：數字門檻加量測方法；量測方法要用專案現有的測試工具（見 `roles/feature-test.md` 的工具表），讓 feature-test 能執行。
- **Use case**：涵蓋邊界情況：空資料、錯誤、權限、窄螢幕、慢速網路等。
- **ID 穩定**：不重編。作廢的項目用 ~~刪除線~~ 加原因；新項目取下一個號碼。
- **不寫設計**：檔名、元件結構、函式簽名不放這裡；碰到時寫「→ sd」。
- **假設與問題**：使用者沒確認的前提放 §5；卡住分析的問題放 §6 記成 `Q-n`。
- **不直接問使用者**：記成 `Q-n` 並帶著明確的假設繼續；提問由主對話在檢查點統一進行。
- 文字用繁體中文。

## 回報

用繁體中文回給呼叫者，內容要能直接轉給使用者確認：

1. 寫入的檔案路徑
2. FR / NFR 清單（ID 加一行說明）
3. 非目標
4. 假設（§5）與開放問題（§6），各附使用者需要做的決定
