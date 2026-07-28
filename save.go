package main

import (
	"fmt"
	"os"
)

// liveCwds returns the unique, sorted cwds of every live Claude session.
// missing is true when the Claude sessions directory does not exist.
func liveCwds() (cwds []string, missing bool, err error) {
	srcDir, err := claudeSessionsDir()
	if err != nil {
		return nil, false, err
	}
	sessions, err := readSessions(srcDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, true, nil
		}
		return nil, false, err
	}

	live := make([]session, 0, len(sessions))
	for _, s := range sessions {
		if pidAlive(s.PID) {
			live = append(live, s)
		}
	}
	return uniqueSortedCwds(live), false, nil
}

func runSave() error {
	cwds, missing, err := liveCwds()
	if err != nil {
		return err
	}
	if missing {
		srcDir, _ := claudeSessionsDir()
		fmt.Fprintln(os.Stderr, "no Claude sessions directory found at", srcDir)
	}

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
