package engines

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"parsing-sessions/model"
)

type AntigravityEngine struct {
	BrainDirs []string
}

func (a *AntigravityEngine) Scan(limit int, since time.Time) ([]model.SessionMeta, error) {
	var results []model.SessionMeta
	seen := make(map[string]bool)

	for _, bDir := range a.BrainDirs {
		if _, err := os.Stat(bDir); os.IsNotExist(err) {
			continue
		}
		entries, err := os.ReadDir(bDir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			sid := e.Name()
			if seen[sid] {
				continue
			}
			tPath := filepath.Join(bDir, sid, ".system_generated", "logs", "transcript.jsonl")
			info, err := os.Stat(tPath)
			if os.IsNotExist(err) {
				continue
			}
			if !since.IsZero() && info.ModTime().Before(since) {
				continue
			}

			meta := scanAgyTranscript(tPath, sid)
			if meta != nil {
				if meta.MessageCount <= 1 && (strings.Contains(meta.Title, "你是專案記憶系統") || strings.Contains(meta.Title, "你是程式碼註解審查員")) {
					continue
				}
				seen[sid] = true
				results = append(results, *meta)
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Start.After(results[j].Start)
	})
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}

func scanAgyTranscript(path, fullID string) *model.SessionMeta {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	var firstTs, lastTs time.Time
	var firstPrompt string
	msgCount := 0
	filesTouched := make(map[string]bool)

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var r struct {
			StepIndex int    `json:"step_index"`
			Source    string `json:"source"`
			Type      string `json:"type"`
			CreatedAt string `json:"created_at"`
			Content   string `json:"content"`
			ToolCalls []struct {
				Name string                 `json:"name"`
				Args map[string]interface{} `json:"args"`
			} `json:"tool_calls"`
		}
		if err := json.Unmarshal(line, &r); err != nil {
			continue
		}

		if r.CreatedAt != "" {
			t, err := time.Parse(time.RFC3339, r.CreatedAt)
			if err == nil {
				if firstTs.IsZero() || t.Before(firstTs) {
					firstTs = t
				}
				if t.After(lastTs) {
					lastTs = t
				}
			}
		}

		if r.Type == "USER_INPUT" {
			msgCount++
			if firstPrompt == "" {
				firstPrompt = CleanUserPrompt(r.Content)
			}
		}

		for _, tc := range r.ToolCalls {
			if editTools[tc.Name] {
				for _, key := range []string{"Path", "path", "file_path"} {
					if fp, ok := tc.Args[key].(string); ok && fp != "" {
						filesTouched[filepath.ToSlash(fp)] = true
						break
					}
				}
			}
		}
	}

	displayTitle := firstPrompt
	if len(displayTitle) > 60 {
		displayTitle = displayTitle[:57] + "..."
	}
	sid := fullID
	if len(sid) > 8 {
		sid = sid[:8]
	}

	return &model.SessionMeta{
		ID:           sid,
		Engine:       "antigravity",
		Start:        firstTs,
		End:          lastTs,
		Duration:     FormatDuration(lastTs.Sub(firstTs)),
		MessageCount: msgCount,
		FilesChanged: len(filesTouched),
		Title:        displayTitle,
		Path:         filepath.ToSlash(path),
	}
}

func (a *AntigravityEngine) Dump(target string, userOnly, toolsOnly, errorsOnly bool, w io.Writer) error {
	file, err := os.Open(target)
	if err != nil {
		return err
	}
	defer file.Close()
	return DumpAgyStream(file, userOnly, toolsOnly, errorsOnly, w)
}

func DumpAgyStream(r io.Reader, userOnly, toolsOnly, errorsOnly bool, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	enc := json.NewEncoder(w)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var r struct {
			StepIndex int    `json:"step_index"`
			Source    string `json:"source"`
			Type      string `json:"type"`
			Status    string `json:"status"`
			CreatedAt string `json:"created_at"`
			Content   string `json:"content"`
			Thinking  string `json:"thinking"`
			ToolCalls []struct {
				Name string                 `json:"name"`
				Args map[string]interface{} `json:"args"`
			} `json:"tool_calls"`
		}
		if err := json.Unmarshal(line, &r); err != nil {
			continue
		}

		if r.Type == "USER_INPUT" {
			prompt := CleanUserPrompt(r.Content)
			if prompt == "" || toolsOnly || errorsOnly {
				continue
			}
			turn := model.Turn{
				Index:     r.StepIndex,
				Timestamp: r.CreatedAt,
				Role:      "user",
				Content:   prompt,
			}
			_ = enc.Encode(turn)
		} else if r.Type == "PLANNER_RESPONSE" || len(r.ToolCalls) > 0 {
			if userOnly {
				continue
			}
			var toolNames []string
			var files []string
			for _, tc := range r.ToolCalls {
				toolNames = append(toolNames, tc.Name)
				if editTools[tc.Name] {
					for _, key := range []string{"Path", "path", "file_path"} {
						if fp, ok := tc.Args[key].(string); ok && fp != "" {
							files = append(files, filepath.ToSlash(fp))
							break
						}
					}
				}
			}

			isErr := r.Status == "ERROR"
			if (toolsOnly && len(toolNames) == 0) || (errorsOnly && !isErr) {
				continue
			}

			role := "assistant"
			if len(toolNames) > 0 && r.Content == "" {
				role = "tool"
			}
			turn := model.Turn{
				Index:     r.StepIndex,
				Timestamp: r.CreatedAt,
				Role:      role,
				Content:   r.Content,
				Tools:     toolNames,
				Files:     files,
				IsError:   isErr,
			}
			_ = enc.Encode(turn)
		} else if r.Status == "ERROR" && errorsOnly {
			turn := model.Turn{
				Index:     r.StepIndex,
				Timestamp: r.CreatedAt,
				Role:      "error",
				ErrorMsg:  r.Content,
				IsError:   true,
			}
			_ = enc.Encode(turn)
		}
	}
	return nil
}

func (a *AntigravityEngine) Grep(pattern string, target string, re *regexp.Regexp, w io.Writer) error {
	file, err := os.Open(target)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	enc := json.NewEncoder(w)

	for scanner.Scan() {
		line := scanner.Bytes()
		if re.Match(line) {
			var r struct {
				StepIndex int    `json:"step_index"`
				Type      string `json:"type"`
				CreatedAt string `json:"created_at"`
			}
			_ = json.Unmarshal(line, &r)
			snippet := string(line)
			if len(snippet) > 200 {
				snippet = snippet[:197] + "..."
			}
			hit := model.GrepHit{
				SessionID: filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(target)))),
				Index:     r.StepIndex,
				Timestamp: r.CreatedAt,
				Role:      r.Type,
				Snippet:   snippet,
			}
			_ = enc.Encode(hit)
		}
	}
	return nil
}
