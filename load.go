package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

const (
	// Pacing between new tabs. A mistimed Cmd+T is harmless (it either
	// makes a spare tab or is swallowed), so this only needs to be long
	// enough for Ghostty to keep up.
	tabInterval = 400 * time.Millisecond
	// How long to wait for shells to claim their directories before
	// reporting anything left unclaimed.
	claimGrace = 3 * time.Second
)

func runLoad() error {
	src, err := sessionsFilePath()
	if err != nil {
		return err
	}
	cwds, err := readLines(src)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("no saved sessions at %s — run `claude-resume save` first\n", src)
			return nil
		}
		return err
	}
	if len(cwds) == 0 {
		fmt.Printf("no saved sessions in %s\n", src)
		return nil
	}
	return restore(cwds)
}

// restore queues the given cwds, then opens one Ghostty tab per entry. Each
// new shell claims its own directory from the queue via `next-target`, so no
// directory path is ever typed into a terminal — a tab that opens late (or
// not at all) can't leak keystrokes into a running Claude session.
func restore(cwds []string) error {
	if _, err := ensureStateDir(); err != nil {
		return err
	}
	if err := clearQueue(); err != nil {
		return fmt.Errorf("clear queue: %w", err)
	}
	if err := writeQueue(cwds, time.Now()); err != nil {
		return fmt.Errorf("write queue: %w", err)
	}

	for i := range cwds {
		if err := openGhosttyTab(i == 0); err != nil {
			fmt.Fprintf(os.Stderr, "warn: open tab %d: %v\n", i+1, err)
		}
		time.Sleep(tabInterval)
	}

	fmt.Printf("opened %d tab(s); each shell claims its directory and runs claude --continue\n", len(cwds))
	reportUnclaimed()
	return nil
}

// reportUnclaimed waits briefly for shells to claim their directories and
// warns about any that were left over, which means a tab failed to open.
func reportUnclaimed() {
	deadline := time.Now().Add(claimGrace)
	for {
		left, err := readQueueEntries()
		if err != nil || len(left) == 0 {
			return
		}
		if time.Now().After(deadline) {
			fmt.Fprintf(os.Stderr, "\nwarn: %d director(ies) were not claimed by a shell:\n", len(left))
			for _, c := range left {
				fmt.Fprintf(os.Stderr, "  %s\n", c)
			}
			fmt.Fprintf(os.Stderr, "a tab may have failed to open — open a tab manually to claim the next one, "+
				"or re-run within %s\n", queueTTL)
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// openGhosttyTab sends Cmd+T to Ghostty. Nothing else is injected.
func openGhosttyTab(first bool) error {
	preDelay := 0.05
	if first {
		preDelay = 0.3
	}

	script := fmt.Sprintf(`
tell application "Ghostty" to activate
delay %.2f
tell application "System Events" to keystroke "t" using command down
`, preDelay)

	cmd := exec.Command("osascript", "-e", script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
