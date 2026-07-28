package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// runResume lists saved snapshots (newest first) and restores the one the
// user picks. An optional numeric argument (1 = newest) skips the prompt.
func runResume(args []string) error {
	snaps, err := listSnapshots()
	if err != nil {
		return err
	}
	if len(snaps) == 0 {
		fmt.Println("no snapshots yet — run `claude-resume checkin` (or install the agent) first")
		return nil
	}

	// Present newest first.
	ordered := make([]snapshot, len(snaps))
	for i, s := range snaps {
		ordered[len(snaps)-1-i] = s
	}

	if len(args) > 0 {
		n, err := strconv.Atoi(strings.TrimSpace(args[0]))
		if err != nil || n < 1 || n > len(ordered) {
			return fmt.Errorf("invalid snapshot number %q (have 1..%d)", args[0], len(ordered))
		}
		return restore(ordered[n-1].Cwds)
	}

	printSnapshotList(ordered)

	choice, err := promptChoice(len(ordered))
	if err != nil {
		return err
	}
	if choice == 0 {
		fmt.Println("cancelled")
		return nil
	}
	return restore(ordered[choice-1].Cwds)
}

func printSnapshotList(ordered []snapshot) {
	fmt.Println("Saved session snapshots (newest first):")
	fmt.Println()
	for i, s := range ordered {
		// Diff against the chronologically previous snapshot (the next one in
		// this newest-first list).
		var summary string
		if i+1 < len(ordered) {
			added, removed := diffCwds(ordered[i+1].Cwds, s.Cwds)
			summary = diffSummary(added, removed)
		}
		fmt.Printf("  [%d] %s  %d dir(s)%s\n",
			i+1, s.Time.Local().Format("2006-01-02 15:04"), len(s.Cwds), summary)
	}
	fmt.Println()
}

func diffSummary(added, removed []string) string {
	if len(added) == 0 && len(removed) == 0 {
		return ""
	}
	parts := make([]string, 0, len(added)+len(removed))
	for _, c := range added {
		parts = append(parts, "+"+filepath.Base(c))
	}
	for _, c := range removed {
		parts = append(parts, "-"+filepath.Base(c))
	}
	return "  (" + strings.Join(parts, " ") + ")"
}

// promptChoice reads a snapshot number from stdin, defaulting to 1 (newest).
// Returns 0 if the user cancels (q / EOF with no default made sense).
func promptChoice(max int) (int, error) {
	fmt.Printf("Pick a snapshot to restore [1-%d, default 1, q to cancel]: ", max)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil && line == "" {
		// EOF / non-interactive: default to newest.
		fmt.Println()
		return 1, nil
	}
	if line == "" {
		return 1, nil
	}
	if line == "q" || line == "Q" {
		return 0, nil
	}
	n, convErr := strconv.Atoi(line)
	if convErr != nil || n < 1 || n > max {
		return 0, fmt.Errorf("invalid choice %q (want 1..%d)", line, max)
	}
	return n, nil
}
