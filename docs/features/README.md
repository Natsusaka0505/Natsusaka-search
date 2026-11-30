# features/

> **摘要**
>
> - 每個 feature 一個資料夾 `features/<slug>/`，由 `/feature-new` 建立。
> - 五份文件用 ID 串起來：FR / NFR → D → TC → T。
> - 狀態寫在各自 `task.md` 的 frontmatter，不另外維護總索引。

## 資料夾結構

```text
features/<slug>/
├── instruction.md   # 原始需求（逐字）、參考資料、釐清紀錄、需求變更
├── sa.md            # 背景目標、FR / NFR、use case、假設、開放問題
├── sd.md            # core 引用、設計、決策、§8 core 變更（delta）
├── test.md          # 測試策略、TC、驗收條件、執行紀錄
├── task.md          # 任務、blockers、進度日誌、feature 狀態
└── assets/
    ├── reference/   # 參考資料：mockup、截圖、範例檔
    ├── test-data/   # 只給手動 / 瀏覽器測試用的資料
    └── evidence/    # 測試截圖
```

## 誰寫哪份

| 檔案 | 撰寫者 |
| --- | --- |
| `instruction.md` | 主對話（逐字記錄） |
| `sa.md` | feature-sa |
| `sd.md`、`sd-<topic>.md` | feature-sd |
| `test.md`、`assets/test-data/`、`assets/evidence/` | feature-test |
| `task.md` | feature-task |

- 角色規則在 `.agents/skills/feature-new/roles/`。Claude Code 透過 subagent 執行；沒有 subagent 的工具由主對話照角色規則撰寫。
- 例外：`task.md` 的 `approved` 由使用者設定，`implemented` 由 `/feature-close` 設定。

## ID

| 前綴 | 意義 | 在哪裡起編 |
| --- | --- | --- |
| `FR` / `NFR` / `UC` | 需求 / use case | sa.md |
| `D` | 設計決策 | sd.md |
| `TC` | 測試案例 | test.md |
| `T` | 任務 | task.md |
| `Q` | 開放問題 | sa.md §6 起編，sd.md §7 接續 |

## slug 規則

- **格式**：小寫英文、數字、連字號（kebab-case），2–4 個字，最多 40 字元：`^[a-z0-9]+(-[a-z0-9]+)*$`
- **命名**：用名詞描述「這是什麼能力」，不寫動作；不放日期、版本、編號；不用 `improvement`、`misc`、`update` 這類籠統的字。
- **唯一**：資料夾不存在（已完成或停用的也算），而且 `git log --all --oneline -- docs/features/<slug>` 沒有結果。
- **不改名**：建立後就固定；範圍大幅改變時開新 feature，舊的標 `deprecated`。

| 需求 | ✓ | ✗ |
| --- | --- | --- |
| 照片詳細頁加拍攝地點地圖 | `photo-map` | `add-photo-map` |
| 文章留言系統 | `comments` | `comments-v2-2026` |
| 文章列表變快 | `post-list-perf` | `improvement` |

slug 會統一用在：資料夾名、frontmatter `feature:`、分支 `feature/<slug>`、commit scope `feat(<slug>):`。

## assets 規則

- 單檔小於 500 KB，檔名用 ASCII kebab-case。
- PDF、設計檔、影片等大型檔案不進 repo，改把 URL 記在 `instruction.md` §2。
- 截圖用 webp。

## 狀態

`draft` → `in-review` → `approved` → `in-progress` → `implemented`；停用為 `deprecated`。

查看所有 feature 的狀態：

```bash
grep -H '^status:' docs/features/*/task.md
```
