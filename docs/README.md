# docs/ — natsusaka-search 系統文件

> **摘要**
>
> - natsusaka-search 的系統分析（SA）與系統設計（SD）文件。
> - 以 feature 為單位組織，`core/` 是系統現況的唯一來源。
> - 寫任何文件前先讀 [`_templates/writing-guide.md`](./_templates/writing-guide.md)。

## 目錄結構

```text
docs/
├── README.md              # 本檔：入口與協作規則
├── .markdownlint.jsonc    # docs/ 專用 lint 設定
├── _templates/            # 模板 + 寫作規範（writing-guide.md）
├── core/                  # 系統現況，single source of truth
├── features/              # 每個 feature 一個資料夾
├── adr/                   # 跨 feature 的架構決策
└── diagrams/              # 全域 mermaid 圖
```

## 第一次來

1. 本檔：知道有什麼、規則是什麼。
2. [`core/README.md`](./core/README.md)：系統現況的索引。
3. [`_templates/writing-guide.md`](./_templates/writing-guide.md)：要寫文件時再讀。

## 常見情境

| 我想 | 做法 |
| --- | --- |
| 開新 feature | `/feature-new <slug> <需求原文>` |
| 審 feature 文件 | `/feature-review <slug>`（建議換撰寫者以外的工具或模型） |
| feature 做完、回補 core | `/feature-close <slug>` |
| 查系統現況 | [`core/README.md`](./core/README.md) 索引 |
| 記架構決策 | 見 [`adr/README.md`](./adr/README.md) |
| 畫圖 | 見 [`diagrams/README.md`](./diagrams/README.md) |
| 看各 feature 狀態 | `grep -H '^status:' docs/features/*/task.md` |

`/` 開頭的是 Claude Code 的打法；Codex、Gemini CLI 直接說「用 feature-new skill：…」。skill 放在 `.agents/skills/`。

## Feature 流程

```mermaid
flowchart LR
    New["/feature-new"] --> Review["/feature-review"]
    Review --> Approve[使用者設 approved]
    Approve --> Impl[實作 + 測試]
    Impl --> Close["/feature-close"]
    Close --> Done([implemented])
```

- 實作期間：完成任務後更新 task.md（feature-task 的 update 模式），跑測試後更新 test.md（feature-test 的 run 模式）。
- 需求變更：追加到 instruction.md §4，再依影響範圍重寫 sa → sd → test / task。

## 協作規則

多個 AI 工具（Claude Code、Codex、Gemini CLI）與人共用這套文件時：

1. **core 是現況的唯一來源**：feature 文件引用 core 的路徑，不重述背景。
2. **一個 feature 一條分支**：分支名 `feature/<slug>`，一個 agent 一個 worktree；同一個 feature 同一時間只在一條分支改文件。
3. **每份文件有固定的撰寫者**（見 [`features/README.md`](./features/README.md)），不改別人負責的檔案。
4. **先認領再動手**：開始做 task.md 的任務前，先在「負責」欄填上自己；日誌每筆標 `[工具]`。
5. **ADR 先取號**：建 ADR 前先 `git fetch` 對照編號（見 [`adr/README.md`](./adr/README.md)）。
6. **不維護手寫的 feature 總索引**：狀態以各 `task.md` 的 frontmatter 為準。
7. **狀態權限**：只有使用者能設 `approved`；只有 `/feature-close` 能設 `implemented`。

## Do / Don't

| Do | Don't |
| --- | --- |
| feature 文件引用 core 路徑 | 在 feature 文件重述背景 |
| 跨 feature 的決策寫 ADR | 決策只寫在 commit message |
| core 透過 `/feature-close` 更新 | 沒有對應的程式變更就改 core |
| 新 feature 開 `features/<slug>/` | 在 `core/` 寫 feature 細節 |
| 要改模板先討論 | 各自在模板加章節 |
