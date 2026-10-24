---
name: parsing-sessions
description: 跨引擎剖析 Claude Code 與 Antigravity 的對話歷程、原始記錄與封存 ZIP 檔。提供 scan、dump、grep 三大極簡 Unix 原語，支援串流抽取人類提示 (--user-only)、工具動作與檔案變更 (--tools-only)、報錯排查 (--errors-only)。當使用者提到「看過去的 session」「分析對話」「用了多少 token」「查當初為什麼改」「週報草稿」「做夢系統數據抽取」「parse-session」時載入。
---

# Parsing Sessions (Unix Core)

採用 Unix 哲學設計：**「Do one thing and do it well」**。核心只負責最純粹的數據解構與管道 (Plumbing)，進階應用全數解耦至任務食譜 (Recipes)。

二進位執行檔路徑：`bin/parse-session.exe`（原生編譯，零外部依賴，毫秒級啟動）。

---

## 三大核心原語 (Core Primitives)

### 1. `scan`（找得到）
快速列出專案與全域的 sessions（支援 Claude Code、Antigravity、ZIP 封存包）。

```bash
# 列出最近 20 個 sessions
bin/parse-session.exe scan

# 篩選過去 7 天的對話
bin/parse-session.exe scan --since 7d

# 掃描指定 zip 封存檔
bin/parse-session.exe scan --zip path/to/archive.zip

# 輸出 NDJSON 供程式消費
bin/parse-session.exe scan --json
```

**輸出欄位**：`SID`、`ENGINE`、`START`、`DURATION`、`MSGS`、`FILES`、`TITLE`。

---

### 2. `dump`（抽得出乾淨結構）
串流讀取指定的 session，過濾掉肥大的思考過程，標準輸出乾淨的 JSONL 流。

```bash
# 1. 只要人類輸入（自動剝除注入的 XML/metadata 標籤）
bin/parse-session.exe dump <SESSION_ID> --user-only

# 2. 只要發生的工具動作與改動的檔案
bin/parse-session.exe dump <SESSION_ID> --tools-only

# 3. 只要報錯與失敗記錄
bin/parse-session.exe dump <SESSION_ID> --errors-only

# 4. 抽取 ZIP 內的特定 session
bin/parse-session.exe dump path/to/brain.zip:<SID>/.../transcript.jsonl --user-only
```

---

### 3. `grep`（搜得到）
在原始 logs 中進行關鍵字與正則匹配，吐出符合的 `step_index`、時間戳與前後文。

```bash
# 全域搜尋
bin/parse-session.exe grep "目標關鍵字"

# 在特定 session 內搜尋
bin/parse-session.exe grep "error" --session <SESSION_ID>

# 在 zip 封存檔中搜尋
bin/parse-session.exe grep "pattern" --zip path/to/brain.zip
```

---

## 任務食譜 (Recipes & Progressive Disclosure)

進階場景與提示詞範本已模組化拆分，直接單層參閱：
- **[examples/live-context-rescue.md](examples/live-context-rescue.md)**：對話過長 / 爆 Token 時提取關鍵轉折自救重新開局。
- **[examples/live-in-flight-refine.md](examples/live-in-flight-refine.md)**：執行中階段性對齊，審視近期 15 步指令是否跑偏。
- **[examples/live-error-triage.md](examples/live-error-triage.md)**：集中診斷，抽取失敗與報錯記錄進行排查。
- **[examples/retro-find-evidence.md](examples/retro-find-evidence.md)**：決策追查，追蹤特定代碼或設計在歷史對話中的原因。
- **[examples/report-weekly-brief.md](examples/report-weekly-brief.md)**：成果自動化，彙整過去一週的工作軌跡與產出草稿。
- **[examples/system-auto-rsi.md](examples/system-auto-rsi.md)**：記憶演化，為做夢系統 (Dreaming) 提供非同步數據流。
