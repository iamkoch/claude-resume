package main

import (
	"os"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestPopQueueOrderAndDrain(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err := ensureStateDir(); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := writeQueue([]string{"/a", "/b", "/c"}, now); err != nil {
		t.Fatal(err)
	}

	var got []string
	for i := 0; i < 3; i++ {
		target, err := popQueue(now)
		if err != nil {
			t.Fatalf("pop %d: %v", i, err)
		}
		got = append(got, target)
	}
	if !reflect.DeepEqual(got, []string{"/a", "/b", "/c"}) {
		t.Fatalf("pop order = %v, want [/a /b /c]", got)
	}

	// Drained: further pops are empty and the file is gone.
	target, err := popQueue(now)
	if err != nil {
		t.Fatal(err)
	}
	if target != "" {
		t.Fatalf("expected empty pop after drain, got %q", target)
	}
	path, _ := queueFilePath()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("queue file should be removed after drain")
	}
}

func TestPopQueueExpired(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err := ensureStateDir(); err != nil {
		t.Fatal(err)
	}
	written := time.Now()
	if err := writeQueue([]string{"/a", "/b"}, written); err != nil {
		t.Fatal(err)
	}

	// A shell starting after the TTL must not claim anything.
	later := written.Add(queueTTL + time.Second)
	target, err := popQueue(later)
	if err != nil {
		t.Fatal(err)
	}
	if target != "" {
		t.Fatalf("expired queue returned %q, want empty", target)
	}
	path, _ := queueFilePath()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expired queue should be deleted")
	}
}

func TestPopQueueRejectsHeaderlessQueue(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err := ensureStateDir(); err != nil {
		t.Fatal(err)
	}
	// A queue written by an older version has no header; treat as expired.
	path, _ := queueFilePath()
	if err := writeLinesAtomic(path, []string{"/a", "/b"}); err != nil {
		t.Fatal(err)
	}
	target, err := popQueue(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if target != "" {
		t.Fatalf("headerless queue returned %q, want empty", target)
	}
}

func TestPopQueueMissingFile(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err := ensureStateDir(); err != nil {
		t.Fatal(err)
	}
	target, err := popQueue(time.Now())
	if err != nil {
		t.Fatalf("pop on missing queue should not error: %v", err)
	}
	if target != "" {
		t.Fatalf("got %q, want empty", target)
	}
}

// Concurrent shell startups must each claim a distinct directory.
func TestPopQueueConcurrentNoDuplicates(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err := ensureStateDir(); err != nil {
		t.Fatal(err)
	}
	want := []string{"/a", "/b", "/c", "/d", "/e", "/f", "/g", "/h"}
	now := time.Now()
	if err := writeQueue(want, now); err != nil {
		t.Fatal(err)
	}

	const workers = 12
	var (
		mu      sync.Mutex
		claimed []string
		wg      sync.WaitGroup
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			target, err := popQueue(now)
			if err != nil {
				t.Errorf("pop: %v", err)
				return
			}
			if target == "" {
				return
			}
			mu.Lock()
			claimed = append(claimed, target)
			mu.Unlock()
		}()
	}
	wg.Wait()

	if len(claimed) != len(want) {
		t.Fatalf("claimed %d entries, want %d: %v", len(claimed), len(want), claimed)
	}
	seen := make(map[string]bool, len(claimed))
	for _, c := range claimed {
		if seen[c] {
			t.Fatalf("directory %q claimed twice", c)
		}
		seen[c] = true
	}
}

func TestReadQueueEntriesIgnoresHeader(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err := ensureStateDir(); err != nil {
		t.Fatal(err)
	}
	if err := writeQueue([]string{"/a", "/b"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	got, err := readQueueEntries()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"/a", "/b"}) {
		t.Fatalf("entries = %v, want [/a /b]", got)
	}
}

func TestClearQueueRemovesFileAndLock(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err := ensureStateDir(); err != nil {
		t.Fatal(err)
	}
	if err := writeQueue([]string{"/a"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	lockPath, _ := queueLockPath()
	if err := os.WriteFile(lockPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := clearQueue(); err != nil {
		t.Fatal(err)
	}
	path, _ := queueFilePath()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("queue file should be gone")
	}
	if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
		t.Fatal("lock file should be gone")
	}
	// Idempotent.
	if err := clearQueue(); err != nil {
		t.Fatalf("second clearQueue: %v", err)
	}
}

func TestStaleLockIsBroken(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err := ensureStateDir(); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := writeQueue([]string{"/a"}, now); err != nil {
		t.Fatal(err)
	}

	// Leave a lock behind, backdated past the staleness threshold.
	lockPath, _ := queueLockPath()
	if err := os.WriteFile(lockPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * lockStaleAfter)
	if err := os.Chtimes(lockPath, old, old); err != nil {
		t.Fatal(err)
	}

	target, err := popQueue(now)
	if err != nil {
		t.Fatalf("pop with stale lock: %v", err)
	}
	if target != "/a" {
		t.Fatalf("got %q, want /a", target)
	}
}
