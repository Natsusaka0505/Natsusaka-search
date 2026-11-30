---
name: feature-new
description: 開新 feature 文件資料夾 docs/features/<slug>/（instruction、sa、sd、test、task 五份文件與 assets/），依序產出需求原文、系統分析、系統設計、測試計畫與任務清單。用於使用者提出新需求、要開 feature、要寫 SA / SD。輸入 slug 與需求原文，例如「feature-new photo-map 在照片詳細頁加拍攝地點地圖」。
---

# Feature New

把一份需求變成 `docs/features/<slug>/` 的五份文件與 `assets/`。所有提問都在主對話進行。

專案：natsusaka-search，以 Go 1.22、React 19 + TypeScript + Vite 與 Elasticsearch 9 搜尋 Natsusaka Blog，並逐筆追查 BM25、kNN（llama.cpp + Qwen3 Embedding）與 Go 端 RRF 評分的本機實驗專案

## 產出

```text
docs/features/<slug>/
├── instruction.md   # 主對話：需求原文（逐字）、參考資料、釐清紀錄、需求變更
├── sa.md            # feature-sa
├── sd.md            # feature-sd
├── test.md          # feature-test（plan）
├── task.md          # feature-task（plan）
└── assets/{reference,test-data,evidence}/
```

規則來源：資料夾結構與 slug 規則見 `docs/features/README.md`；寫法見 `docs/_templates/writing-guide.md`。

## 角色怎麼執行

角色規則在本 skill 的 `roles/` 資料夾：`roles/feature-sa.md`、`roles/feature-sd.md`、`roles/feature-test.md`、`roles/feature-task.md`。

- **Claude Code**：委派同名 subagent（`.claude/agents/feature-*.md`）。prompt 要帶齊 `slug`、`date`、`owner`、`tool`、模式與資料夾路徑；subagent 從零開始，不知道對話內容。
- **Codex、Gemini CLI 等沒有 subagent 的工具**：主對話 Read `roles/<角色>.md` 照做。一次只讀一個角色，寫完再讀下一個。

## 流程

### 1. 解析輸入

- `slug`：使用者有給就用；沒給就從需求擬 2–3 個候選讓使用者選。
- 需求原文：slug 之後的全部文字，或使用者訊息中描述需求的原文，**逐字保留**。沒給就請使用者貼上。
- 參考檔：使用者給的檔案路徑、截圖、URL。

### 2. 檢查 slug

依序檢查，任一不符就停下來問使用者：

1. 符合 `^[a-z0-9]+(-[a-z0-9]+)*$`，2–4 個字，最多 40 字元；是名詞、不帶動作、日期、版本或編號。
2. `docs/features/<slug>/` 不存在。
3. 其他分支也沒用過：有 remote 就先 `git fetch`，再跑 `git log --all --oneline -- docs/features/<slug>`，結果要是空的。

### 3. 分支

目前在 `main` 時，建議開 `feature/<slug>` 分支（或 worktree），問使用者要不要切換。

### 4. 建資料夾

```bash
mkdir -p docs/features/<slug>
cp -R docs/_templates/feature/assets docs/features/<slug>/assets
```

- 參考檔複製進 `assets/reference/`，改成 ASCII kebab-case 檔名。超過 500 KB 的圖片先壓縮；PDF、設計檔、影片等大型檔案不進 repo，URL 交給 instruction §2。
- 取得 `date`（`date +%F`）、`owner`（`git config user.name`）、`tool`（自己的工具名：claude / codex / gemini）。

### 5. instruction.md（主對話）

1. Read `docs/_templates/feature/instruction.template.md`。
2. 寫入 `docs/features/<slug>/instruction.md`：
   - §1：需求原文**逐字**貼進 markdownlint-disable 區塊內的引言，不摘要、不改寫、不翻譯、不修錯字。
   - §2：每個參考檔一列，加上外部 URL；沒有就寫「（無）」。
   - §3、§4：保留表頭，不填資料列。
   - frontmatter：`feature`、`owner`、`created`、`updated`。

### 6. sa.md

執行 feature-sa。

### 7. 檢查點

把 feature-sa 回報的 FR / NFR、非目標、假設、開放問題整理給使用者，一次問完。

- 回答記進 `instruction.md` §3（主對話直接編輯）。
- FR 有增減 → 再跑一次 feature-sa。
- 使用者說先不確認 → 照現有假設往下，開放問題留著。

### 8. sd.md、test.md、task.md

依序執行：

1. feature-sd：回報中「需 ADR」的決策先記下，最後一起回報。
2. feature-test（模式 `plan`）。
3. feature-task（模式 `plan`）。

### 9. 自查與回報

1. `npx markdownlint-cli2 "docs/features/<slug>/*.md"`，並確認相對連結都存在。
2. 回報：
   - 建立的檔案、引用的 core、sd §8 列出的 core 變更
   - 需要 ADR 的決策（建立方式見 `docs/adr/README.md`）
   - 還開著的 `Q-n`
   - 下一步：`/feature-review <slug>`（建議換另一個工具或模型）→ 使用者把 task.md 的 `status` 改成 `approved` → 實作 → `/feature-close <slug>`

## 實作期間

| 時機 | 做法 |
| --- | --- |
| 完成任務 | feature-task 模式 `update`，附完成的 `T-n` 與 commit / PR |
| 跑測試 | feature-test 模式 `run`，指定環境與要跑的 `TC-n` |
| 需求變更 | 主對話把變更追加到 instruction §4，再依影響範圍重跑 sa → sd → test / task |
| 全部完成 | `/feature-close <slug>` |

## 注意事項

- 需求原文逐字保留，不先自己摘要或改寫。
- 每個角色只寫自己的檔案。主對話只直接改 `instruction.md`，以及使用者核准時把 task.md 的 `status` 改成 `approved`。
- 文字用繁體中文。
