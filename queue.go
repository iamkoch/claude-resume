package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// The queue file holds the directories that freshly-started shells should
// claim, one per line, behind a header carrying an expiry:
//
//	# claude-resume-queue expires=1769000000
//	/Users/me/code/one
//	/Users/me/code/two
//
// Shells pop entries via `claude-resume next-target`. The expiry stops a
// terminal opened much later from claiming a leftover entry.
const (
	queueHeaderPrefix = "# claude-resume-queue expires="
	queueTTL          = 5 * time.Minute
	lockTimeout       = 2 * time.Second
	lockStaleAfter    = 10 * time.Second
)

func queueLockPath() (string, error) {
	d, err := stateDir()
	if err != nil {
		return "", err
	}
	return d + "/queue.lock", nil
}

// withQueueLock runs fn while holding an exclusive lock, so concurrent
// shell startups can't pop the same entry.
func withQueueLock(fn func() error) error {
	lockPath, err := queueLockPath()
	if err != nil {
		return err
	}
	deadline := time.Now().Add(lockTimeout)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			f.Close()
			defer os.Remove(lockPath)
			return fn()
		}
		if !os.IsExist(err) {
			return err
		}
		// Break a lock left behind by a shell that died mid-pop.
		if fi, statErr := os.Stat(lockPath); statErr == nil && time.Since(fi.ModTime()) > lockStaleAfter {
			os.Remove(lockPath)
			continue
		}
		if time.Now().After(deadline) {
			return errors.New("timeout acquiring queue lock")
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// writeQueue replaces the queue with cwds, expiring at now+queueTTL.
func writeQueue(cwds []string, now time.Time) error {
	path, err := queueFilePath()
	if err != nil {
		return err
	}
	lines := make([]string, 0, len(cwds)+1)
	lines = append(lines, queueHeaderPrefix+strconv.FormatInt(now.Add(queueTTL).Unix(), 10))
	lines = append(lines, cwds...)
	return writeLinesAtomic(path, lines)
}

// parseQueue splits raw queue lines into its expiry and its entries. A file
// with no recognised header is treated as expired, so stale queues written
// by an older version are discarded rather than acted on.
func parseQueue(lines []string) (expires time.Time, entries []string, ok bool) {
	for _, ln := range lines {
		if strings.HasPrefix(ln, queueHeaderPrefix) {
			secs, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(ln, queueHeaderPrefix)), 10, 64)
			if err != nil {
				return time.Time{}, nil, false
			}
			expires, ok = time.Unix(secs, 0), true
			continue
		}
		if strings.HasPrefix(ln, "#") {
			continue
		}
		entries = append(entries, ln)
	}
	return expires, entries, ok
}

// readQueueEntries returns the unclaimed directories, ignoring expiry.
func readQueueEntries() ([]string, error) {
	path, err := queueFilePath()
	if err != nil {
		return nil, err
	}
	lines, err := readLines(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	_, entries, _ := parseQueue(lines)
	return entries, nil
}

// popQueue atomically removes and returns the next queued directory.
// It returns "" when the queue is absent, empty, or expired.
func popQueue(now time.Time) (string, error) {
	path, err := queueFilePath()
	if err != nil {
		return "", err
	}

	var target string
	err = withQueueLock(func() error {
		lines, err := readLines(path)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}

		expires, entries, ok := parseQueue(lines)
		if !ok || now.After(expires) {
			// Expired or unrecognised: drop it so it can't fire later.
			os.Remove(path)
			return nil
		}
		if len(entries) == 0 {
			os.Remove(path)
			return nil
		}

		target = entries[0]
		rest := entries[1:]
		if len(rest) == 0 {
			return os.Remove(path)
		}
		out := make([]string, 0, len(rest)+1)
		out = append(out, queueHeaderPrefix+strconv.FormatInt(expires.Unix(), 10))
		out = append(out, rest...)
		return writeLinesAtomic(path, out)
	})
	if err != nil {
		return "", err
	}
	return target, nil
}

// clearQueue removes the queue and any lock left over from a previous run.
func clearQueue() error {
	path, err := queueFilePath()
	if err != nil {
		return err
	}
	lockPath, err := queueLockPath()
	if err != nil {
		return err
	}
	os.Remove(lockPath)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// runNextTarget prints the next queued directory for a starting shell to
// claim. Prints nothing when there is nothing to claim.
func runNextTarget() error {
	target, err := popQueue(time.Now())
	if err != nil {
		return err
	}
	if target == "" {
		return nil
	}
	fmt.Println(target)
	return nil
}
