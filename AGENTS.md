# AGENTS.md

Natsusaka Search：用 Go、React 和 Elasticsearch 搜尋 Natsusaka Blog，並追查每筆 BM25、kNN、RRF 結果。

<!-- docs-init:start -->
## Documentation（docs/）

本專案的系統分析與設計文件在 `docs/`。動 `docs/` 之前先讀 [`docs/README.md`](docs/README.md)，撰寫時遵守 [`docs/_templates/writing-guide.md`](docs/_templates/writing-guide.md)。

- `docs/core/`：系統現況的唯一來源。開發新功能前先讀相關的 core，feature 文件引用 core、不重述。
- `docs/features/<slug>/`：每個 feature 五份文件加 `assets/`。
- `docs/adr/`：跨 feature 的架構決策。

### Feature 流程（skill 放在 `.agents/skills/`）

| Skill | 用途 |
| --- | --- |
| `feature-new` | 開新 feature：`<slug> <需求原文>` |
| `feature-review` | 審 feature 文件（建議用撰寫者以外的工具或模型） |
| `feature-close` | feature 完成後回寫 core、確認 ADR、標 `implemented` |

沒有 subagent 的工具：依序照 `.agents/skills/feature-new/roles/*.md` 的角色規則，在主對話撰寫。

### 協作規則

- 一個 feature 一條分支 `feature/<slug>`；同一個 feature 同一時間只在一條分支改文件。
- 開始做 task.md 的任務前，先在「負責」欄認領；日誌每筆標 `[工具]`。
- 建 ADR 前先 `git fetch` 對照編號（見 `docs/adr/README.md`）。
- `approved` 只由使用者設定；`implemented` 只由 feature-close 設定。
<!-- docs-init:end -->
