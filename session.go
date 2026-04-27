package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"syscall"
)

type session struct {
	PID int    `json:"pid"`
	CWD string `json:"cwd"`
}

func claudeSessionsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "sessions"), nil
}

func stateDir() (string, error) {
	if xdg := os.Getenv("XDG_STATE_HOME"); xdg != "" {
		return filepath.Join(xdg, "claude-resume"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "claude-resume"), nil
}

func sessionsFilePath() (string, error) {
	d, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "sessions.txt"), nil
}

func queueFilePath() (string, error) {
	d, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "queue.txt"), nil
}

func ensureStateDir() (string, error) {
	d, err := stateDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		return "", err
	}
	return d, nil
}

func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	if err == nil {
		return true
	}
	return errors.Is(err, syscall.EPERM)
}

func readSessions(dir string) ([]session, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]session, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		p := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: read %s: %v\n", p, err)
			continue
		}
		var s session
		if err := json.Unmarshal(data, &s); err != nil {
			fmt.Fprintf(os.Stderr, "warn: parse %s: %v\n", p, err)
			continue
		}
		if s.CWD == "" {
			continue
		}
		out = append(out, s)
	}
	return out, nil
}

func uniqueSortedCwds(sessions []session) []string {
	seen := make(map[string]struct{}, len(sessions))
	for _, s := range sessions {
		seen[s.CWD] = struct{}{}
	}
	cwds := make([]string, 0, len(seen))
	for c := range seen {
		cwds = append(cwds, c)
	}
	sort.Strings(cwds)
	return cwds
}

func writeLinesAtomic(path string, lines []string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	for _, ln := range lines {
		if _, err := fmt.Fprintln(tmp, ln); err != nil {
			tmp.Close()
			return err
		}
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func readLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	start := 0
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			line := string(data[start:i])
			if line != "" {
				out = append(out, line)
			}
			start = i + 1
		}
	}
	if start < len(data) {
		tail := string(data[start:])
		if tail != "" {
			out = append(out, tail)
		}
	}
	return out, nil
}
