package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"parsing-sessions/engines"
	"parsing-sessions/model"
)

func getUserHome() string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		return home
	}
	if p := os.Getenv("USERPROFILE"); p != "" {
		return p
	}
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	return "."
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "scan":
		runScan(os.Args[2:])
	case "dump":
		runDump(os.Args[2:])
	case "grep":
		runGrep(os.Args[2:])
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`parse-session: Fast Unix Core for LLM Session Intelligence (Claude & Antigravity)

Usage:
  parse-session scan [--zip <path>] [--since <date|7d>] [--limit <N>] [--json]
  parse-session dump <SESSION_OR_PATH> [--user-only] [--tools-only] [--errors-only]
  parse-session grep <PATTERN> [--session <SESSION_OR_PATH>] [--zip <path>]`)
}

// ---------------- scan ----------------

func runScan(args []string) {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	zipPath := fs.String("zip", "", "Scan a specific zip file")
	sinceStr := fs.String("since", "", "Filter since date (YYYY-MM-DD or 7d, 24h)")
	limit := fs.Int("limit", 20, "Max items (0 = no limit)")
	jsonOut := fs.Bool("json", false, "Output NDJSON instead of table")
	_ = fs.Parse(args)

	since := parseSince(*sinceStr)
	var metas []model.SessionMeta

	home := getUserHome()
	claudeDir := filepath.Join(home, ".claude", "projects")
	claudeEng := &engines.ClaudeEngine{ProjectsDir: claudeDir}
	cMetas, _ := claudeEng.Scan(*limit, since)
	metas = append(metas, cMetas...)

	agyDirs := []string{
		filepath.Join(home, ".gemini", "antigravity-cli", "brain"),
		filepath.Join(home, ".gemini", "antigravity", "brain"),
	}
	agyEng := &engines.AntigravityEngine{BrainDirs: agyDirs}
	aMetas, _ := agyEng.Scan(*limit, since)
	metas = append(metas, aMetas...)

	if *zipPath != "" {
		zEng := &engines.ZipEngine{ZipPath: *zipPath}
		zMetas, _ := zEng.Scan(*limit, since)
		metas = append(metas, zMetas...)
	} else {
		// 動態掃描使用者目錄下的存檔 zip (如 brain.zip 或 session_*.zip)，避免寫死單一檔名
		var candidateZips []string
		if matches, err := filepath.Glob(filepath.Join(home, "session_*.zip")); err == nil {
			candidateZips = append(candidateZips, matches...)
		}
		if _, err := os.Stat(filepath.Join(home, "brain.zip")); err == nil {
			candidateZips = append(candidateZips, filepath.Join(home, "brain.zip"))
		}
		for _, zp := range candidateZips {
			zEng := &engines.ZipEngine{ZipPath: zp}
			zMetas, _ := zEng.Scan(5, since)
			metas = append(metas, zMetas...)
		}
	}

	sort.Slice(metas, func(i, j int) bool {
		return metas[i].Start.After(metas[j].Start)
	})
	if *limit > 0 && len(metas) > *limit {
		metas = metas[:*limit]
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		for _, m := range metas {
			_ = enc.Encode(m)
		}
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "SID\tENGINE\tSTART\tDURATION\tMSGS\tFILES\tTITLE")
	for _, m := range metas {
		startStr := "?"
		if !m.Start.IsZero() {
			startStr = m.Start.Local().Format("2006-01-02 15:04")
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t%d\t%s\n",
			m.ID, m.Engine, startStr, m.Duration, m.MessageCount, m.FilesChanged, m.Title)
	}
	_ = w.Flush()
}

// ---------------- dump ----------------

func runDump(args []string) {
	fs := flag.NewFlagSet("dump", flag.ExitOnError)
	userOnly := fs.Bool("user-only", false, "Extract only human prompts")
	toolsOnly := fs.Bool("tools-only", false, "Extract only tool calls and modified files")
	errorsOnly := fs.Bool("errors-only", false, "Extract only errors and failures")

	// 支援在 session 參數前或後傳入 flag
	var flags []string
	var targets []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
		} else {
			targets = append(targets, arg)
		}
	}
	_ = fs.Parse(flags)

	if len(targets) < 1 {
		fmt.Fprintln(os.Stderr, "dump requires target SESSION ID or file path")
		os.Exit(1)
	}
	target := targets[0]
	resolved, engineType := resolveTarget(target)
	if resolved == "" {
		fmt.Fprintf(os.Stderr, "Session or file not found: %s\n", target)
		os.Exit(1)
	}

	switch engineType {
	case "claude":
		eng := &engines.ClaudeEngine{}
		if err := eng.Dump(resolved, *userOnly, *toolsOnly, *errorsOnly, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "dump error: %v\n", err)
			os.Exit(1)
		}
	case "antigravity":
		eng := &engines.AntigravityEngine{}
		if err := eng.Dump(resolved, *userOnly, *toolsOnly, *errorsOnly, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "dump error: %v\n", err)
			os.Exit(1)
		}
	case "zip":
		eng := &engines.ZipEngine{}
		if err := eng.Dump(resolved, *userOnly, *toolsOnly, *errorsOnly, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "dump error: %v\n", err)
			os.Exit(1)
		}
	}
}

// ---------------- grep ----------------

func runGrep(args []string) {
	fs := flag.NewFlagSet("grep", flag.ExitOnError)
	sessionTarget := fs.String("session", "", "Filter specific session ID or file")
	zipPath := fs.String("zip", "", "Search inside zip file")
	_ = fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "grep requires a search PATTERN")
		os.Exit(1)
	}
	pattern := fs.Arg(0)
	re, err := regexp.Compile("(?i)" + pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid regex pattern: %v\n", err)
		os.Exit(1)
	}

	if *zipPath != "" {
		zEng := &engines.ZipEngine{ZipPath: *zipPath}
		_ = zEng.Grep(pattern, *zipPath, re, os.Stdout)
		return
	}

	if *sessionTarget != "" {
		resolved, engineType := resolveTarget(*sessionTarget)
		if resolved == "" {
			fmt.Fprintf(os.Stderr, "Target session not found: %s\n", *sessionTarget)
			os.Exit(1)
		}
		if engineType == "claude" {
			eng := &engines.ClaudeEngine{}
			_ = eng.Grep(pattern, resolved, re, os.Stdout)
		} else if engineType == "antigravity" {
			eng := &engines.AntigravityEngine{}
			_ = eng.Grep(pattern, resolved, re, os.Stdout)
		} else {
			eng := &engines.ZipEngine{}
			_ = eng.Grep(pattern, resolved, re, os.Stdout)
		}
		return
	}

	// 全域 grep
	home := getUserHome()
	claudeDir := filepath.Join(home, ".claude", "projects")
	claudeEng := &engines.ClaudeEngine{ProjectsDir: claudeDir}
	cMetas, _ := claudeEng.Scan(20, time.Time{})
	for _, m := range cMetas {
		_ = claudeEng.Grep(pattern, m.Path, re, os.Stdout)
	}

	agyDirs := []string{
		filepath.Join(home, ".gemini", "antigravity-cli", "brain"),
		filepath.Join(home, ".gemini", "antigravity", "brain"),
	}
	agyEng := &engines.AntigravityEngine{BrainDirs: agyDirs}
	aMetas, _ := agyEng.Scan(20, time.Time{})
	for _, m := range aMetas {
		_ = agyEng.Grep(pattern, m.Path, re, os.Stdout)
	}
}

func resolveTarget(target string) (string, string) {
	if strings.Contains(target, ".zip:") {
		return target, "zip"
	}
	if strings.HasSuffix(strings.ToLower(target), ".zip") {
		return target, "zip"
	}
	if fi, err := os.Stat(target); err == nil && !fi.IsDir() {
		if strings.Contains(target, "antigravity") || strings.Contains(target, "transcript.jsonl") {
			return target, "antigravity"
		}
		return target, "claude"
	}

	home := getUserHome()
	for _, b := range []string{
		filepath.Join(home, ".gemini", "antigravity-cli", "brain"),
		filepath.Join(home, ".gemini", "antigravity", "brain"),
	} {
		entries, err := os.ReadDir(b)
		if err == nil {
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), target) {
					tPath := filepath.Join(b, e.Name(), ".system_generated", "logs", "transcript.jsonl")
					if _, err := os.Stat(tPath); err == nil {
						return tPath, "antigravity"
					}
				}
			}
		}
	}

	cDir := filepath.Join(home, ".claude", "projects")
	pEntries, err := os.ReadDir(cDir)
	if err == nil {
		for _, pe := range pEntries {
			if pe.IsDir() {
				files, err := os.ReadDir(filepath.Join(cDir, pe.Name()))
				if err == nil {
					for _, f := range files {
						if !f.IsDir() && strings.HasSuffix(f.Name(), ".jsonl") && strings.HasPrefix(f.Name(), target) {
							return filepath.Join(cDir, pe.Name(), f.Name()), "claude"
						}
					}
				}
			}
		}
	}

	return "", ""
}

func parseSince(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	if strings.HasSuffix(s, "d") {
		var days int
		if _, err := fmt.Sscanf(s, "%dd", &days); err == nil {
			return time.Now().AddDate(0, 0, -days)
		}
	}
	if strings.HasSuffix(s, "h") {
		var hours int
		if _, err := fmt.Sscanf(s, "%dh", &hours); err == nil {
			return time.Now().Add(-time.Duration(hours) * time.Hour)
		}
	}
	t, err := time.Parse("2006-01-02", s)
	if err == nil {
		return t
	}
	return time.Time{}
}
