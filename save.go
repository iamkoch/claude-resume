package main

import (
	"fmt"
	"os"
)

func runSave() error {
	srcDir, err := claudeSessionsDir()
	if err != nil {
		return err
	}
	sessions, err := readSessions(srcDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintln(os.Stderr, "no Claude sessions directory found at", srcDir)
			return writeEmpty()
		}
		return err
	}

	live := make([]session, 0, len(sessions))
	for _, s := range sessions {
		if pidAlive(s.PID) {
			live = append(live, s)
		}
	}

	cwds := uniqueSortedCwds(live)

	if _, err := ensureStateDir(); err != nil {
		return err
	}
	out, err := sessionsFilePath()
	if err != nil {
		return err
	}
	if err := writeLinesAtomic(out, cwds); err != nil {
		return err
	}

	fmt.Printf("saved %d session(s) to %s\n", len(cwds), out)
	return nil
}

func writeEmpty() error {
	if _, err := ensureStateDir(); err != nil {
		return err
	}
	out, err := sessionsFilePath()
	if err != nil {
		return err
	}
	return writeLinesAtomic(out, nil)
}
