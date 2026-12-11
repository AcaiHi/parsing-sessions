package engines

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"
	"testing"

	"parsing-sessions/model"
)

func buildSyntheticClaudeTranscript(turns int) []byte {
	var buf bytes.Buffer
	for i := 0; i < turns; i++ {
		fmt.Fprintf(&buf, `{"type":"user","timestamp":"2026-12-10T01:00:00Z","message":{"role":"user","content":"第 %d 輪需求：請檢查 config.yaml 並跑一次回歸測試"}}`+"\n", i)
		fmt.Fprintf(&buf, `{"type":"assistant","timestamp":"2026-12-10T01:00:05Z","message":{"role":"assistant","content":[{"type":"text","text":"正在檢查檔案與執行測試"},{"type":"tool_use","id":"tool_%d","name":"Bash","input":{"command":"go test ./..."}}]}}`+"\n", i)
		if i%5 == 0 {
			fmt.Fprintf(&buf, `{"type":"api-request-blob","timestamp":"2026-12-10T01:00:06Z","message":{"role":"system","content":"%s"}}`+"\n", strings.Repeat("system context padding ", 40))
		}
	}
	return buf.Bytes()
}

// BenchmarkDumpClaudeStream measures streaming dump throughput on a 1,000-turn (~2,200-line) transcript.
func BenchmarkDumpClaudeStream(b *testing.B) {
	payload := buildSyntheticClaudeTranscript(1000)
	opts := model.DumpOptions{
		ToolsOnly: true,
		WithArgs:  true,
		Tail:      20,
	}
	b.SetBytes(int64(len(payload)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := DumpClaudeStreamWithOptions(bytes.NewReader(payload), opts, io.Discard); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCenteredSnippet measures UTF-8 centered snippet extraction on a ~4KB multi-byte JSON line.
func BenchmarkCenteredSnippet(b *testing.B) {
	line := strings.Repeat("中文背景文字填充內容用於模擬長對話紀錄中的大段輸出，", 60) + "TARGET_TOKEN_42" + strings.Repeat("，後續還有更多說明文字內容", 60)
	re := regexp.MustCompile("(?i)TARGET_TOKEN_42")
	b.SetBytes(int64(len(line)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CenteredSnippet(line, re, 80)
	}
}
