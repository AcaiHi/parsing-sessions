# 成果自動化：彙整過去一週的工作軌跡與產出草稿

## 何時使用
週五產出週報、專案成果結案或準備簡報素材時。

## 管道指令 (Pipeline)

```bash
# 列出過去 7 天所有活躍對話
parse-session scan --since 7d

# 匯出特定重要 session 的動作與檔案改動
parse-session dump <SESSION_ID> --tools-only
```

## 代理人提示詞食譜 (Prompt Recipe)

```text
請根據過去一週的 session 列表與檔案修改紀錄，撰寫一份條理分明的週報草稿：
1. 本週完成之核心功能與里程碑。
2. 跨專案涉及的代碼改動與重要產物。
3. 遇到並已解決的技術難點。
4. 下週待辦規劃。
```
