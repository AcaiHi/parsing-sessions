# parsing-sessions：讓 AI 讀懂你過去的每一段對話

[![CI](https://github.com/AcaiHi/parsing-sessions/actions/workflows/ci.yml/badge.svg)](https://github.com/AcaiHi/parsing-sessions/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AcaiHi/parsing-sessions)](https://github.com/AcaiHi/parsing-sessions/releases)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](src/go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**繁體中文** | [English](README.en.md)

你每天跟 Claude Code 和 Antigravity 講了很多事：討論設計、修 bug、做決定、臨時改方向。這些內容其實都存在電腦裡（`~/.claude/projects/` 和 `~/.gemini/antigravity*/brain/` 底下的 `.jsonl` 檔，甚至你封存起來的 `.zip`），只是散落在幾十個甚至幾百個 session 裡，平常根本不會回頭翻。

這個專案同時是一個**零依賴 Go 原生 CLI 工具**與 **Agent Skill**，做的事很單純：**讓目前的 Agent 直接跨引擎把這些對話找出來、過濾乾淨、切出重點給你看**。你可以拿來寫週報、跨工具接力（「幫我看一下另一個工具剛剛做到哪」）、找回「上次那個結論到底為什麼那樣定」，或是在對話太長快爆掉時把關鍵轉折抽出來重新開局。

**目錄**：[它能幫你做什麼](#它能幫你做什麼) · [它怎麼運作](#它怎麼運作為什麼不會爆上下文) · [實戰演化與實測數據](#實戰演化與實測數據) · [最常用的時機](#最常用的時機) · [下提示的小技巧](#下提示的小技巧) · [進階：自己跑 CLI](#進階自己跑-cli) · [常見問題](#常見問題) · [檔案結構](#檔案結構) · [安裝](#安裝) · [版本演進](CHANGELOG.md)

---

## 它能幫你做什麼

| 你想做的事 | 直接這樣跟 Agent 說 |
|---|---|
| 跨工具接力看進度 | 「幫我讀一下 Claude Code 最新那個 session 做到哪了」 |
| 回顧一段時間做了什麼 | 「整理一下我過去 7 天在這個專案做了哪些事、改了哪些檔」 |
| 做週報草稿 | 「幫我彙整這禮拜的工作軌跡，出一份週報草稿」 |
| 找回某次討論的結論 | 「查一下我們當初為什麼決定用這個架構？從歷史對話找根據」 |
| 找某個檔案或設定在哪聊過 | 「幫我在過去 30 天的對話搜一下 `config.yaml` 是哪次改的」 |
| 對話太長想乾淨重開 | 「這個對話太長了，幫我把關鍵需求、轉折和改過的檔案抽出來交接」 |
| 排查反覆踩坑的錯誤 | 「把這次對話所有的報錯紀錄抓出來，幫我歸納到底卡在哪」 |
| 接續某個指定對話 | 「幫我把 `afb612a9` 最後 15 句我交代的事項列出來，確認有沒有漏」 |

不用記任何指令或參數，用平常講話的方式問就好。Agent 會自己判斷要用這個 skill，並挑出對應的查詢方式。

---

## 它怎麼運作（為什麼不會爆上下文）

原始的對話紀錄其實非常肥：裡面塞滿了長篇的模型思考過程（thinking）、系統自動注入的技能清單、API 請求副本，以及動輒幾萬行的工具輸出。如果讓 Agent 直接硬開 `.jsonl` 或把整份對話倒進來，很容易把上下文灌爆、甚至搜出一堆系統雜訊。

所以這個工具採用 Unix 哲學，把底層拆成一個**原生編譯的 Go 極簡核心（`parse-session`，約 2.7 MB 零依賴單一執行檔）**，只做三件最純粹的事，再把高階場景拆成可選讀的任務食譜：

```mermaid
flowchart LR
    subgraph Sources["多引擎對話來源"]
        CC["Claude Code (~/.claude/projects)"]
        AGY["Antigravity (~/.gemini/antigravity*/brain)"]
        ZIP["封存 ZIP 包 (session_*.zip / brain.zip)"]
    end

    subgraph Core["Go Unix Core (parse-session)"]
        SCAN["scan (活躍時間排序 / 引擎與專案篩選 / 濾空子代理)"]
        GREP["grep (排除系統噪音 / 關鍵字置中 UTF-8 片段)"]
        DUMP["dump (串流清洗 / --tail / --from..to / --with-args)"]
    end

    subgraph Output["乾淨 NDJSON 與應用層"]
        NDJSON["標準化 NDJSON 串流"]
        RECIPES["examples/ 六大任務食譜"]
        AGENT["Agent 只讀精準重點"]
    end

    CC --> Core
    AGY --> Core
    ZIP --> Core
    SCAN --> NDJSON
    GREP --> NDJSON
    DUMP --> NDJSON
    NDJSON --> AGENT
    RECIPES --> AGENT
```

### 它幫你把哪些雜訊先清掉了

- **模型思考過程與系統注入副本**：自動剝除冗長的 thinking、`api-request-blob`、`skill_listing`、`queue-operation`，以及 `<system-reminder>`、`<agent-message>`、`<local-command-*>` 等系統提醒外殼。
- **空殼子代理洗版**：Antigravity 開多代理協作時常會一口氣產生十幾個沒有人類輸入（`MSGS=0`）的內部 worker 紀錄，預設會先幫你藏起來，避免把清單前幾頁洗光（真的想看隨時可加 `--include-subagents` 帶出來）。
- **跨日長對話沉底與亂碼**：統一以「最後活躍時間 (`end`)」排序，不會因為某個專案對話是上週開的就沉到清單最底；所有標題與搜尋片段皆以字元（rune）為單位安全截斷，不會把中文字切半變亂碼。

---

## 實戰演化與實測數據

這個工具不是一次寫完就放著的玩具，而是歷經五個版本（從早期只支援 Claude Code 的 Python 腳本 → 加入 Antigravity → 重寫成 Go Unix Core → 補修 `--errors-only` → 基於真實使用紀錄的演化強化）逐步磨出來的，完整歷程見 [CHANGELOG.md](CHANGELOG.md)。

在 `v1.2.0` 迭代中，我先盤點了近 30 天跨引擎共 **106 個真實使用 session（420 次 CLI 呼叫）**，整理出最高頻的靜默 bug 與繞路模式（例如 `grep` 旗標位置導致靜默失效、385 筆空殼子代理洗版、超過 100 次被迫 pipe Python 切片），寫成 Red → Green 端對端回歸測試，並用**沒有對話記憶的獨立輕量模型（Fresh Context Eval）**跑同題對照實測（詳細證據存於 [evals/eval-record.json](evals/eval-record.json)）：

| 評估指標 | v1.1.0（Baseline） | v1.2.0（Candidate） | 實測改善 |
|---|---|---|---|
| 獨立子代理完成 3 題真實查詢所需命令數 | 8 次（含 1 次路徑失敗、多次重試） | **3 次**（零失敗、零重試） | **-62.5%** |
| `grep "<kw>" --session <SID>` 準確率 | 旗標被忽略，混入 4 個其他 session；且 0/136 筆 snippet 見到關鍵字 | 精準鎖定單一 8 碼 session，每筆 snippet 皆以關鍵字置中且 UTF-8 合法 | 消除靜默資料錯誤 |
| 14 天 Antigravity 清單掃描 | 被預設 20 筆截斷＋385 筆空殼子代理洗版 | 1 條指令直出全部真實對話，且跨日活躍對話排最前 | 零手動二次過濾 |

### 效能基準測試（Go Micro-Benchmarks）

實測環境：Intel Core i7-14700F, Windows amd64, Go 1.24（可於 `src/` 執行 `go test -run='^$' -bench=. -benchmem ./engines` 重現）：

| Benchmark 項目 | 測試負載 | 單次耗時 | 吞吐量 |
|---|---|---|---|
| `BenchmarkDumpClaudeStream` | 1,000 輪（約 2,200 行含中文、`tool_use` 與系統噪音）＋ `--tools-only --with-args --tail 20` | **6.58 ms/op** | **91.81 MB/s** |
| `BenchmarkCenteredSnippet` | 約 4 KB 多位元組中文長行正則置中截取 | **35.4 us/op** | **198.48 MB/s**（5 allocs/op） |
| 編譯後二進位大小（`-ldflags "-s -w"`） | Windows amd64 零依賴單一執行檔 | **2.70 MB** | — |

---

## 最常用的時機

### 1. 跨引擎接力或開工前對齊

> 「讀取一下 Claude Code 最新的 session，整理目前改到哪、下一步要做什麼」
> 「列出過去 14 天內 Antigravity 討論過的所有對話，不要包含背景子代理」

不用切換視窗自己慢慢翻紀錄，Agent 會直接用 `scan --engine` 鎖定目標引擎與最近活躍的對話，把脈絡接上。

### 2. 寫到一半：考古與補細節

> 「我們當初為什麼改掉那個預設值？幫我翻過去 30 天的對話找原因」
> 「幫我只看 `afb612a9` 第 460 到 510 步之間呼叫了哪些工具、動了哪些檔」

透過 `grep` 精準定位到 8 碼 session ID 與步驟編號後，再用 `dump --from --to` 和 `--with-args` 只拉出那一段前後文與工具參數，幾秒就能還原當時的因果。

### 3. 對話太長、跑偏或卡在報錯迴圈

> 「把這個對話最後 15 次我的指示抓出來，檢查一下剛剛有沒有漏掉我改過的要求」
> 「幫我把這次對話所有失敗報錯集中列出來，不要再猜了」

直接用 `dump --user-only --tail 15` 或 `dump --errors-only` 切出重點，不需要整份對話重讀，就能乾淨對齊或打包交接重開一局。

---

## 下提示的小技巧

- **講清楚時間範圍**：「今天」「過去 7 天」「過去 30 天」「從 2026-11-01 開始」都可以；有給時間範圍時，工具預設會列出該期間全部對話，不會偷偷只截前 20 筆。
- **直接點名引擎或專案可以更快**：「只看 Claude Code」「只看 Antigravity」「只看 `my-app` 這個專案」。
- **找決策時給具體關鍵字**：給函式名、檔名或中英文關鍵字（例如「`retry` 或 重試策略」），比講「上次那個設定」好找得多。
- **想看實際動了什麼細節就明講**：「順便看工具參數（改了哪個檔、跑了什麼指令）」或「只看最後 10 步就好」。
- **已經知道 8 碼 ID 就直接貼上**：例如 `afb612a9`，Agent 可以直接精準搜尋或切片，完全不用全機掃描。

---

## 進階：自己跑 CLI

不透過 Agent 也可以直接在終端機跑。核心是單一原生 Go 執行檔，不需要 Python，所有子命令的旗標放在位置參數前面或後面都支援：

```bash
EXE=~/.claude/skills/parsing-sessions/bin/parse-session.exe   # macOS / Linux 省略 .exe

# 1. scan：依最後活躍時間列出對話
$EXE scan                                         # 最近 20 個對話（預設排除 MSGS=0 子代理）
$EXE scan --since 14d --engine antigravity        # 過去 14 天所有 Antigravity 對話（不截斷）
$EXE scan --since 30d --project my-app --json     # 篩選專案並輸出 NDJSON
$EXE scan --since 7d --include-subagents          # 連同內部子代理一起列出
$EXE scan --zip path/to/archive.zip               # 掃描封存 ZIP 內的對話

# 2. dump：抽取乾淨 NDJSON 串流
$EXE dump afb612a9 --user-only --tail 15          # 只取最後 15 條人類輸入
$EXE dump afb612a9 --from 460 --to 510 --max-chars 300   # 只切特定步驟區間並限字數
$EXE dump afb612a9 --tools-only --with-args       # 看呼叫了哪些工具、簡要參數與改動的檔案
$EXE dump afb612a9 --errors-only                  # 只看失敗與報錯步驟

# 3. grep：正則搜尋（預設不分大小寫、自動排掉系統噪音、關鍵字置中顯示）
$EXE grep "目標關鍵字" --session afb612a9          # 只在指定 session 內搜尋
$EXE grep "目標關鍵字" --since 30d                 # 全域搜尋過去 30 天所有對話
$EXE grep "pattern" --zip path/to/archive.zip     # 在封存 ZIP 內搜尋
$EXE grep "pattern" --session afb612a9 --include-system  # 需要連系統紀錄一起搜時

# 查看版本
$EXE --version
```

完整的旗標清單與 `--json` 真實欄位名稱（例如 `id`、`message_count`、`files_changed`、`tool_args`）請見 [SKILL.md](SKILL.md)。

---

## 常見問題

**Q：它會不會亂改我的專案或對話紀錄？**
不會。整個工具完全唯讀，只讀取 `~/.claude/projects/`、`~/.gemini/antigravity*/brain/` 或你指定的 `.zip` 檔，不會修改任何原始紀錄。

**Q：為什麼有些背景跑的子代理對話在 `scan` 裡沒看到？**
為了避免多代理協作一次生出幾十個空殼把清單洗爆，`scan` 預設會略過沒有人類輸入（`MSGS=0`）的 Antigravity 子代理，以及背景審查 hook 產生的單次噪音。如果真的需要查子代理紀錄，跟 Agent 說「包含子代理」或加上 `--include-subagents` 就會全部列出來。

**Q：跟早期 Python 版有什麼不同？**
原本的 Python 版需要多層 subagent 腳本搬運資料，最初只支援 Claude Code，後來才擴充支援 Antigravity；新版改以原生 Go 編譯成單一執行檔，啟動為毫秒級、零外部依賴，同時支援 Claude Code、Antigravity 與 ZIP 封存包，並直接內建原生切片（`--tail`、`--from`/`--to`、`--max-chars`、`--with-args`），大幅減少代理寫臨時腳本繞路的機會。從 `v0.1.0` 到現在的完整演進脈絡與設計取捨可看 [CHANGELOG.md](CHANGELOG.md)。

**Q：支援哪些作業系統？**
Windows（amd64）、macOS（Apple Silicon arm64 / Intel amd64）與 Linux（amd64）皆可直接在 [GitHub Releases](https://github.com/AcaiHi/parsing-sessions/releases) 下載預編譯執行檔，或透過 Go 1.24+ 從原始碼一條指令編譯。

---

## 檔案結構

```text
parsing-sessions/
├── README.md              繁體中文使用與設計說明
├── README.en.md           English documentation
├── CHANGELOG.md           從 v0.1.0（CC-only Python）到 Go Unix 核心的完整演進歷程
├── LICENSE                MIT License
├── SKILL.md               給 Agent 載入的核心指令規格與 JSON Schema
├── .github/workflows/     自動化 CI（Ubuntu + Windows + 4 平台編譯）與 Release 發佈管線
├── src/                   Go 原生核心原始碼、端對端回歸測試與微基準測試
│   ├── main.go
│   ├── main_test.go
│   ├── model/
│   └── engines/           Claude Code、Antigravity、ZIP 三引擎解析器
├── examples/              六大任務食譜（交接自救、階段對齊、錯誤排查、決策考古、週報、做夢系統）
└── evals/                 回歸測項（evals.json）與乾淨環境實測紀錄（eval-record.json）
```

---

## 安裝

### 方式一：從 GitHub Releases 直接下載執行檔（免安裝 Go）

1. 下載此 skill 到你的技能目錄：
   ```bash
   git clone https://github.com/AcaiHi/parsing-sessions.git ~/.claude/skills/parsing-sessions
   ```
2. 前往 [Releases](https://github.com/AcaiHi/parsing-sessions/releases) 下載對應作業系統的二進位檔，放入 `~/.claude/skills/parsing-sessions/bin/parse-session`（Windows 為 `parse-session.exe`）。

### 方式二：從原始碼自行編譯（需 Go 1.24+）

```bash
git clone https://github.com/AcaiHi/parsing-sessions.git ~/.claude/skills/parsing-sessions
cd ~/.claude/skills/parsing-sessions/src
go build -ldflags "-s -w -X main.version=v1.2.0" -o ../bin/parse-session.exe .   # macOS / Linux 省略 .exe

# 選用：執行完整回歸測試確認環境正常
go test -race -v ./...
```

裝好之後開一個新的對話，直接問「幫我看看過去 7 天我做了什麼？」就能開始用了。
