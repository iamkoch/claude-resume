package main

import (
	"fmt"
	"time"
)

// runCheckin captures a snapshot of the current live sessions, but only when
// the set of cwds differs from the most recent snapshot. It is meant to be
// invoked on a timer (see install-agent). Empty sets are never snapshotted.
func runCheckin() error {
	cwds, _, err := liveCwds()
	if err != nil {
		return err
	}

	if len(cwds) == 0 {
		fmt.Println("check-in: no live sessions; nothing to snapshot")
		return nil
	}

	latest, err := latestSnapshot()
	if err != nil {
		return err
	}
	if latest != nil && sameCwds(latest.Cwds, cwds) {
		fmt.Printf("check-in: unchanged (%d session(s)); no new snapshot\n", len(cwds))
		return nil
	}

	name, err := writeSnapshot(cwds, time.Now())
	if err != nil {
		return err
	}
	if err := pruneSnapshots(); err != nil {
		return err
	}

	fmt.Printf("check-in: saved snapshot %s (%d session(s))\n", name, len(cwds))
	return nil
}
