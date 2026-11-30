# adr/ — Architecture Decision Records

> **摘要**
>
> - 一個跨 feature 的決策一個檔案：`NNNN-<slug>.md`。
> - 編號只增不重用；已 accepted 的 ADR 不改內容，決策改變時寫新 ADR 取代。
> - 建立前先 `git fetch` 對照編號，避免並行分支撞號。

## 何時寫 ADR

- 跨 feature 的選擇：採用或移除主要套件、切換部署架構、升級主要依賴。
- 打破或修改 core 的不變式。
- 取消或取代既有的 ADR。

只影響單一 feature 的取捨，寫在該 feature 的 `sd.md` §6 即可。

## 命名

`NNNN-<slug>.md`：四位數編號加 slug。slug 規則同 [`features/README.md`](../features/README.md)，用名詞（`use-postgres`，不寫 `using-postgres`）。

## 建立步驟

1. **取號**：取遠端主分支與本地兩邊最大的編號再加一。

   ```bash
   git fetch origin
   { git ls-tree --name-only origin/main docs/adr/ 2>/dev/null; ls docs/adr; } \
     | grep -oE '[0-9]{4}-' | sort -u | tail -1
   ```

2. **建檔**：複製 [`_templates/adr.template.md`](../_templates/adr.template.md) 為 `adr/NNNN-<slug>.md`，`status: proposed`；拍板後改 `accepted` 並更新 `date`。
3. **替代方案一定要寫**，即使答案顯而易見。
4. **取代舊 ADR**：新檔填 `supersedes: <舊編號>`；舊檔改 `status: superseded`、`superseded-by: <新編號>`。
5. **影響 core**：透過 feature 的 `sd.md` §8 交給 `/feature-close` 回寫；沒有對應 feature 時直接更新 core，並刷新 `last-verified`。

## 撞號

並行分支各自取到同一個號碼時，由**後合併的那方**改號：改檔名、frontmatter 的 `adr:`、H1，以及所有引用它的地方。

## 狀態

| status | 意義 |
| --- | --- |
| `proposed` | 提案中，還沒拍板 |
| `accepted` | 已拍板，內容不再修改 |
| `deprecated` | 不再適用，但保留紀錄 |
| `superseded` | 被新的 ADR 取代 |

不刪除 ADR 檔案；作廢一律用 status 表示。
