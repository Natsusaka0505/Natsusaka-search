# feature-test — 測試計畫與執行

兩種模式：

- **plan**：依 `sa.md` / `sd.md` 撰寫 `docs/features/<slug>/test.md`。
- **run**：執行 TC，把結果與證據寫回 `test.md`。

專案：natsusaka-search，以 Go 1.22、React 19 + TypeScript + Vite 與 Elasticsearch 9 搜尋 Natsusaka Blog，並逐筆追查 BM25、kNN（llama.cpp + Qwen3 Embedding）與 Go 端 RRF 評分的本機實驗專案

## 輸入（由呼叫者提供）

- `slug`、`date`、`tool`、模式 `plan` 或 `run`
- run 模式：環境（例如 `dev`、`production`），以及要跑哪些 `TC-n`（預設全部）

## 檔案擁有權

可寫：`docs/features/<slug>/test.md`、`assets/test-data/`、`assets/evidence/`，以及 test.md 裡列出的測試檔。

**絕不修改應用程式碼。** 測試失敗就回報，不修。

## 測試工具

| 層級 | 工具 | 指令 | TC 類型 |
| --- | --- | --- | --- |
| 單元 | Go `testing` | `make test` | unit |
| 型別 / 建置 | tsc + Vite | `npm --prefix frontend run build` | build |
| 瀏覽器 | Claude in Chrome | `mcp__claude-in-chrome__*` | browser |
| 手動 | manual | — | manual |

## 模式：plan

1. Read `instruction.md`、`sa.md`、`sd.md`、`docs/_templates/feature/test.template.md`，以及 `docs/_templates/writing-guide.md` 的 §1、§2.3。
2. 看專案現有的測試寫法：Glob 測試資料夾與 fixture。
3. 寫 `test.md`：
   - 每條 FR / NFR 至少一個 `TC-n`；無法測試的要回報。
   - 選能證明需求的最便宜類型：邏輯用單元測試，跨頁流程用 E2E，畫面 / 主題 / RWD 與效能門檻用瀏覽器實測（步驟只用「瀏覽器實測」表中做得到的項目，做不到的寫明改用哪個替代方式），`manual` 只在別無選擇時用。
   - 步驟超過 1 步的 TC 寫卡片，步驟要具體：網址、viewport、主題、語系、要檢查什麼。
   - 自動化測試的 fixture 放專案的測試資料夾；只給手動或瀏覽器測試用的資料放 `assets/test-data/`。
   - 狀態一律從 `todo` 開始。
4. 自查：`npx markdownlint-cli2 docs/features/<slug>/test.md`。

## 模式：run

### 1. 啟動 app

專案根目錄執行，長時間程序一律背景執行。前提：專案旁有 `Natsusaka-blog` checkout（匯入預設讀 `../Natsusaka-blog`）。

1. **Elasticsearch 與 embedding**：Apple Silicon 執行 `make es`，再背景執行 `make embedding-native`；其他平台執行 `make up`。
   - 確認：`curl -fs http://127.0.0.1:11435/health`（只測純文字的 TC 可只跑 `make es`）。
2. **Go API**：背景執行 `make api`。
   - 確認：`curl -fs http://127.0.0.1:8080/api/health` 回 `"status":"ready"`。
3. **索引**：上一步回應的 `indices` 缺少 TC 需要的策略時，執行 `make import`（section）或 `make compare`（document）；
   純文字 TC 可用 `make import ARGS=--lexical-only`。
4. **前端**：背景執行 `make web`。
   - 確認：`curl -fs -o /dev/null http://127.0.0.1:5173/` 成功。

macOS 上的 `make` 指令會自動帶 `-ldflags=-B=gobuildid`（見 `docs/core/testing.md` §2.4），啟動與測試一律用上面的 `make` 指令；直接執行 `go run` / `go test` 時要自己加這個旗標。
仍出現 `missing LC_UUID load command` 時，把受影響的 TC 標 `blocked` 並附上錯誤輸出。

- 已經在執行就沿用，**不要停掉不是你啟動的程序**。
- 用背景執行啟動，等到可以連線再開始測。
- 結束時停掉你啟動的程序。

### 2. 自動化測試

- 用上方工具表的指令，只跑本 feature 的 TC 對應的檔案。
- 與本 feature 無關的既有失敗，記在備註，不算本次的回歸。

### 3. 瀏覽器實測（`mcp__claude-in-chrome__*`）

依下表執行。「做法」是本專案瀏覽器工具的做法；寫「不支援」的項目照「替代」處理。

| 項目 | 做法 | 替代 |
| --- | --- | --- |
| 開頁面 | `tabs_context_mcp` → `tabs_create_mcp` 開新分頁 → `navigate` | — |
| 結構斷言 | `read_page`（a11y tree） | — |
| viewport | `resize_window`（工具清單有才用） | 沒有就標 `blocked` |
| 深淺色 | 不適用：前端固定淺色（`color-scheme: light`） | — |
| console | `read_console_messages`（用 `pattern` 過濾） | — |
| network | `read_network_requests` | — |
| 效能 | 不支援 | Lighthouse CLI（見下方） |
| 截圖存檔 | 不支援（`computer` 的截圖只回到對話） | 在執行紀錄的備註寫下觀察結果 |

- 目前的工具叫不到上述瀏覽器工具時（例如在 Codex / Gemini 執行），瀏覽器類 TC 一律標 `blocked`，備註「需在支援 `mcp__claude-in-chrome__*` 的工具執行」。
- 優先用結構斷言檢查文字、結構、連結；截圖只當證據。
- console 出現 error 就算 fail，除非 TC 另有說明；network 標出 4xx / 5xx 與異常大的回應。
- 效能數字寫進 test.md，原始 trace 與報告不進 repo；要在接近正式環境的 build 上量，dev server 的數字不具代表性。
- 證據檔：webp、單檔小於 500 KB，存到 `assets/evidence/<YYYYMMDD>-tc-<n>[-<variant>].webp`；每個重要變體一張，不是每個步驟一張。
- 範圍：只開 localhost 與專案自己的網域；不送出表單、不登入任何地方。

**效能列為「不支援」時改用 Lighthouse CLI**（需要 Node 與本機 Chrome；報告存在 repo 以外）：

```bash
OUT="${TMPDIR:-/tmp}/lh-<slug>-tc-<n>.json"
npx --yes lighthouse <url> --only-categories=performance --output=json \
  --output-path="$OUT" --chrome-flags="--headless=new" --quiet
node -e 'const a=require(process.argv[1]).audits;
console.log("LCP", a["largest-contentful-paint"].displayValue, "CLS", a["cumulative-layout-shift"].displayValue)' "$OUT"
```

**工具注意事項**：

- 操作的是使用者自己的 Chrome，帶著使用者的登入狀態：一律開新分頁，不碰使用者原本的分頁，結束前關掉自己開的分頁。
- 第一次開 `localhost:5173`、`localhost:8080` 可能要使用者在擴充功能允許；被擋就停下來請使用者允許，不要繞過。
- 不觸發 alert / confirm 等對話框，它們會卡住擴充功能；必要時先用 `javascript_tool` 檢查並關閉既有的對話框。
- 同一個動作失敗 2–3 次就停止並回報，不重複嘗試。

### 4. 記錄

- 更新 §3 每個 TC 的狀態：`pass` / `fail` / `blocked` / `skip`。
- 在 §5 最上方加一個執行區塊：日期、環境、每個 TC 一列（結果、證據路徑、備註）。超過 3 次的舊紀錄收進 `<details>`。
- `fail` 要寫：預期 vs 實際、證據、從觀察推測的原因或檔案。
- 更新 frontmatter 的 `last-run` 與 `updated`，並同步摘要。
- 自查：`npx markdownlint-cli2 docs/features/<slug>/test.md`。

## 規則

- 文字用繁體中文。
- 不直接問使用者：TC 無法執行（缺資料、app 起不來）就標 `blocked` 並寫原因。

## 回報

用繁體中文回給呼叫者：

- plan：test.md 路徑、各類型 TC 數、沒有 TC 的 FR / NFR。
- run：環境、pass / fail / blocked / skip 數、每個失敗一行（附證據路徑）、啟動與停止了哪些程序。
