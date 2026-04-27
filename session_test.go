package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestReadSessions(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "1.json"), `{"pid":1,"cwd":"/tmp/a"}`)
	writeFile(t, filepath.Join(dir, "2.json"), `{"pid":2,"cwd":"/tmp/b","name":"x"}`)
	writeFile(t, filepath.Join(dir, "bad.json"), `not json`)
	writeFile(t, filepath.Join(dir, "nocwd.json"), `{"pid":3}`)
	writeFile(t, filepath.Join(dir, "ignored.txt"), `whatever`)

	got, err := readSessions(dir)
	if err != nil {
		t.Fatalf("readSessions: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 sessions, got %d: %+v", len(got), got)
	}
}

func TestUniqueSortedCwds(t *testing.T) {
	in := []session{
		{PID: 1, CWD: "/b"},
		{PID: 2, CWD: "/a"},
		{PID: 3, CWD: "/b"},
		{PID: 4, CWD: "/c"},
	}
	got := uniqueSortedCwds(in)
	want := []string{"/a", "/b", "/c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}

func TestPidAlive(t *testing.T) {
	if !pidAlive(os.Getpid()) {
		t.Fatal("current process should be alive")
	}
	if pidAlive(0) {
		t.Fatal("pid 0 should not be alive")
	}

	// Fork a short-lived child, confirm alive while running, dead after exit.
	cmd := exec.Command("sleep", "0.2")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start sleep: %v", err)
	}
	pid := cmd.Process.Pid
	if !pidAlive(pid) {
		t.Fatalf("child pid %d should be alive", pid)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("wait: %v", err)
	}
	// Give the kernel a beat to reap.
	time.Sleep(20 * time.Millisecond)
	if pidAlive(pid) {
		t.Fatalf("child pid %d should be dead after exit", pid)
	}
}

func TestWriteReadLinesRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.txt")
	lines := []string{"/a/b", "/c/d", "/e f/g"}
	if err := writeLinesAtomic(path, lines); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := readLines(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !reflect.DeepEqual(got, lines) {
		t.Fatalf("want %v, got %v", lines, got)
	}
}

func TestStateDirRespectsXDG(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/tmp/xdgtest")
	d, err := stateDir()
	if err != nil {
		t.Fatalf("stateDir: %v", err)
	}
	if d != "/tmp/xdgtest/claude-resume" {
		t.Fatalf("unexpected state dir: %s", d)
	}
}

func TestShellSingleQuote(t *testing.T) {
	cases := map[string]string{
		"/tmp/a":         `'/tmp/a'`,
		"/tmp/it's":      `'/tmp/it'\''s'`,
		"/tmp/no quote":  `'/tmp/no quote'`,
		"":               `''`,
	}
	for in, want := range cases {
		if got := shellSingleQuote(in); got != want {
			t.Errorf("shellSingleQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAppleScriptString(t *testing.T) {
	cases := map[string]string{
		`plain`:          `"plain"`,
		`with "quote"`:   `"with \"quote\""`,
		`back\slash`:     `"back\\slash"`,
		`both "x" \y`:    `"both \"x\" \\y"`,
	}
	for in, want := range cases {
		if got := appleScriptString(in); got != want {
			t.Errorf("appleScriptString(%q) = %q, want %q", in, got, want)
		}
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
