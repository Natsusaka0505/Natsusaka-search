# diagrams/ — 全域圖

> **摘要**
>
> - 放跨 feature 的全域圖（系統總覽、部署架構等），格式為 mermaid `.mmd`。
> - feature 專屬的圖放 `features/<slug>/` 內，或直接內嵌在該份 md。
> - 用 [mermaid.live](https://mermaid.live) 預覽；VS Code 與 GitHub 都能渲染 md 內的 mermaid 區塊。

## 放哪裡

| 情境 | 位置 |
| --- | --- |
| 全域系統圖 | `docs/diagrams/<name>.mmd` |
| feature 專屬圖 | `docs/features/<slug>/` 內嵌，或 `<slug>/diagrams/<name>.mmd` |
| core 內的輔助圖 | 直接內嵌在 core 的 md |

檔名用 kebab-case，例：`system-overview.mmd`。

## 圖的類型

| 類型 | 用途 |
| --- | --- |
| `flowchart` | 架構、資料流、依賴關係 |
| `sequenceDiagram` | 時序、API 呼叫順序 |
| `erDiagram` | 資料模型 |
| `stateDiagram-v2` | 狀態機 |

## 風格

- **開頭兩行註解**：`%% <主題>`、`%% 維護：<要與哪份文件同步>`
- **方向**：系統總覽用 `TB`，流程圖可用 `LR`。
- **節點形狀**：服務 `[Service]`、使用者或 actor `([User])`、資料庫或儲存 `[(Storage)]`
- **分組**：同一個部署單位或雲端服務用 `subgraph` 包起來。
- **節點文字要短**：長文字用 `<br/>` 換行；超過 10 個節點就拆成多張圖。

```mermaid
%% 系統總覽
%% 維護：與 docs/core/ 同步

flowchart TB
    User([使用者])

    subgraph Cloud [雲端服務]
        direction TB
        App[App Server]
        DB[(Database)]
    end

    User --> App
    App --> DB
```
