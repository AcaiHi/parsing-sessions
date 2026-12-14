# Changelog

本檔案記錄 `parsing-sessions` 從早期只支援 Claude Code 的 Python 腳本，一路演進為跨引擎（Claude Code、Antigravity、ZIP）原生 Go Unix 核心的完整打磨歷程與關鍵架構取捨。

---

## [1.2.1] - 2026-12-14

接入跨倉庫靜態品質守門員 `AcaiHi/skill-ci`（`skill-hygiene.yml@v1`）並徹底解除本機專屬路徑耦合（#4）。

### Changed
- **CI 接入 `hygiene` 品質閘道**：於 `.github/workflows/ci.yml` 新增獨立 `hygiene` job，對每次 push 與 PR 自動執行開源 Skill 衛生檢查。
- **跨平台 `PATH` 命令契約**：將 `SKILL.md`、`README.md` 與 `examples/*.md` 中的 `$EXE` 與個人技能中樞路徑樣板全面改為直接呼叫 `parse-session`，並於 `README.md` / `README.en.md` 補齊放進 `PATH` 與 `go install` 標準安裝步驟。
- **測試路徑中立化與引擎目錄顯式標註**：將 `src/main_test.go` 的範例路徑改為跨平台中立佔位符，並僅對 `src/main.go` 實際讀取 Claude Code 與 Antigravity 對話目錄之處加上 `skill-lint:allow:no-hardcoded-engine-dir`。

---

## [1.2.0] - 2026-12-11

透過 `/evolving-workflows` 盤點近 30 天跨引擎共 106 個實際使用紀錄（累計 420 次 CLI 呼叫），針對實戰中最常踩到的靜默資料 bug、高頻重複繞路與文件漂移進行證據驅動演化，補齊 CI/CD 跨平台發佈管線與雙語文件，並通過端對端回歸測試與無上下文 Fresh Eval 驗證（#1、#2）。

### 為什麼這樣改
- 實測發現 `grep "pattern" --session <SID>` 因 Go 標準 `flag` 套件限制，會靜默忽略放在關鍵字後面的 `--session` 與 `--zip`，默默變成全域搜尋；且 `snippet` 硬切行首 200 bytes，導致搜完仍看不到關鍵字前後文。
- 近 30 天有逾 7 成使用者在呼叫工具後仍被迫 pipe 臨時 Python 腳本或手動 `Select-String`，主要原因是 `scan --since` 被預設 20 筆截斷、Antigravity `MSGS=0` 空殼子代理洗版、`dump` 缺少原生切片與工具參數預覽。

### Fixed
- **`grep` 旗標重排與系統噪音過濾**：支援所有子命令將旗標放在位置參數前或後；相容 `-i`；預設排除 `skill_listing`、`api-request-blob`、`queue-operation`（提供 `--include-system` 開關）。
- **關鍵字置中與合法 UTF-8 截斷**：`grep` 的 `snippet` 改以匹配位置為中心前後各擷取一段，全面改用字元（rune）截斷避免中文出現 `\ufffd`；所有引擎統一輸出 8 碼標準化 `session_id` 與單行標題。
- **`scan` 活躍時間排序與資料清洗**：跨引擎合併改依最後活躍時間 `end` 排序（跨日長對話不再沉底）；預設隱藏 `message_count == 0` 的 Antigravity 子代理空殼（提供 `--include-subagents`）；跨平台清洗 Antigravity 工具參數中多包一層的引號與雙斜線路徑；`CleanUserPrompt` 補濾 `<system-reminder>`、`<agent-message>` 與 `<cross-session-message>`。

### Added
- **`scan` 原生篩選與智慧不截斷**：新增 `--engine <claude|antigravity|agy|zip>`、`--project <substr>`；指定 `--since` 且未顯式提供 `--limit` 時自動不限筆數。
- **`dump` 原生切片與工具參數預覽**：新增 `--tail <N>`、`--from <idx>`、`--to <idx>`、`--max-chars <N>` 與 `--with-args`（精簡印出檔案路徑或指令），大幅減少外部 pipe。
- **`grep` 時間與筆數控制**：新增 `--since` 與 `--limit`（預設每引擎 50；給 `--since` 時預設不限）。
- **版本注入與微基準測試**：新增 `--version`（支援 `-ldflags "-X main.version=..."`）與可重跑基準測試 `src/engines/bench_test.go`（`DumpClaudeStream` 91.81 MB/s、`CenteredSnippet` 198.48 MB/s）。
- **自動化 CI/CD 與開源門面**：新增 MIT `LICENSE`、`.github/workflows/ci.yml`（Ubuntu + Windows 跑 `go vet` 與 `go test -race` 及四平台交叉編譯）與 `.github/workflows/release.yml`（推 tag 自動編譯 Windows / macOS / Linux 四平台執行檔與 `checksums.txt` 上架 GitHub Releases）。
- **雙語文件與實測留存**：升級 `README.md`（保留口語場景風格＋Mermaid 架構圖＋Badges＋實測數據）、新增英文版 `README.en.md`、新增端對端回歸與邊界測試 `src/main_test.go`，並更新 `evals/evals.json` 與 `evals/eval-record.json`。

### Changed & Removed
- 更新 `SKILL.md` 與 `examples/*.md`，明列跨平台完整執行檔路徑與真實 JSON 鍵名（`id`、`message_count`、`files_changed` 等）。
- 移除過時 Python 殘留與無效連結（`agents/session-reader.md`）。

---

## [1.1.0] - 2026-11-03

針對 Claude Code 實際排錯場景補修 `--errors-only` 抽取邏輯，並建立首批 Go 單元測試。

### Fixed & Added
- 於 `src/engines/claude.go` 維護 `tool_use_id` 對工具名稱的映射，讓 `dump --errors-only` 能準確回報報錯的工具名稱與文字（相容字串型與區塊陣列型 `content`）。
- 嚴格僅由 `type="user"` 行抽取工具錯誤，排除 `api-request-blob` 重複計入。
- 新增 `truncateRunes` 限制每筆錯誤輸出為 300 字元且維持合法 UTF-8，並新增 `src/engines/claude_test.go` 覆蓋錯誤抽取、UTF-8 截斷與其他模式不變性。

---

## [1.0.0] - 2026-10-24

**Go Unix Core 大重構**：由原本的 Python 多代理搬運架構，全面重寫為原生 Go 極簡三原語核心，並納入 ZIP 封存與模組化任務食譜。

### Added & Changed
- 以零外部依賴的原生 Go（`src/main.go`、`src/model/`、`src/engines/`）實作 `scan`、`dump`、`grep` 三大核心原語，毫秒級啟動並輸出標準 NDJSON。
- 獨立拆出三大引擎解析器：`claude.go`（Claude Code）、`antigravity.go`（Antigravity IDE 與 CLI `brain/`）與 `zip.go`（封存 ZIP 檔，支援動態 glob 掃描 `session_*.zip` 與 `brain.zip`）。
- 內建 `CleanUserPrompt` 與思考過程過濾，並自動略過 `AppData-Local-Temp` 與背景審查 hook 噪音。
- 將六大實務場景模組化抽至 `examples/`：`live-context-rescue`、`live-in-flight-refine`、`live-error-triage`、`retro-find-evidence`、`report-weekly-brief`、`system-auto-rsi`。

---

## [0.2.0] - 2026-10-20

跨出單一工具限制，在既有的 Python 腳本上首度支援 Antigravity 對話紀錄。

### Added
- 在 `scripts/parse_session.py` 中新增 Antigravity `brain/*/transcript.jsonl` 掃描路徑與自動引擎辨識 `get_transcript_engine()`，讓 Claude Code 與 Antigravity 的歷史對話能納入同一份查詢清單。
- 整合進跨平台共享技能目錄，開啟跨 Agent 共用同一套對話剖析工具的起點。

---

## [0.1.0] - 2026-09-23

首次發佈，專注於解決 Claude Code 歷史對話分散、長週期回顧容易爆上下文的問題。

### Added
- 實作純標準庫 Python 腳本 `scripts/parse_session.py`（604 行），支援 Claude Code `~/.claude/projects/*.jsonl` 的清單（`list`）、搜尋（`search`）、統計（`stats`）、檢視（`show`）與批次匯出（`export`）。
- 設計多層分工架構（`prep -> reader -> merger -> section`）與專用 `agents/session-reader.md` 及 `reference/` 規範檔，支援週報、專案回顧與歷史結論檢索。
- 撰寫以日常提問與使用場景為導向的 `README.md` 與初版 `evals/evals.json`。
