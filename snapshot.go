package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const (
	snapPrefix   = "snap-"
	snapSuffix   = ".txt"
	snapTimeFmt  = "20060102T150405Z"
	maxSnapshots = 100
)

// snapshot is one saved set of session cwds, captured at a point in time.
type snapshot struct {
	Name string    // file name, e.g. snap-20260723T143000Z.txt
	Time time.Time // parsed from the file name (UTC)
	Cwds []string  // unique, sorted cwds
}

func snapshotsDir() (string, error) {
	d, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "snapshots"), nil
}

func ensureSnapshotsDir() (string, error) {
	d, err := snapshotsDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		return "", err
	}
	return d, nil
}

// listSnapshots returns all saved snapshots sorted oldest-first.
func listSnapshots() ([]snapshot, error) {
	dir, err := snapshotsDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]snapshot, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !isSnapshotName(name) {
			continue
		}
		t, err := parseSnapshotTime(name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: skip %s: %v\n", name, err)
			continue
		}
		cwds, err := readLines(filepath.Join(dir, name))
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: read %s: %v\n", name, err)
			continue
		}
		out = append(out, snapshot{Name: name, Time: t, Cwds: cwds})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
	return out, nil
}

func latestSnapshot() (*snapshot, error) {
	snaps, err := listSnapshots()
	if err != nil {
		return nil, err
	}
	if len(snaps) == 0 {
		return nil, nil
	}
	return &snaps[len(snaps)-1], nil
}

func isSnapshotName(name string) bool {
	return len(name) > len(snapPrefix)+len(snapSuffix) &&
		name[:len(snapPrefix)] == snapPrefix &&
		filepath.Ext(name) == snapSuffix
}

func parseSnapshotTime(name string) (time.Time, error) {
	stamp := name[len(snapPrefix) : len(name)-len(snapSuffix)]
	return time.Parse(snapTimeFmt, stamp)
}

func snapshotName(t time.Time) string {
	return snapPrefix + t.UTC().Format(snapTimeFmt) + snapSuffix
}

// writeSnapshot writes cwds to a timestamped snapshot file.
func writeSnapshot(cwds []string, t time.Time) (string, error) {
	dir, err := ensureSnapshotsDir()
	if err != nil {
		return "", err
	}
	name := snapshotName(t)
	path := filepath.Join(dir, name)
	if err := writeLinesAtomic(path, cwds); err != nil {
		return "", err
	}
	return name, nil
}

// pruneSnapshots keeps at most maxSnapshots, deleting the oldest.
func pruneSnapshots() error {
	snaps, err := listSnapshots()
	if err != nil {
		return err
	}
	if len(snaps) <= maxSnapshots {
		return nil
	}
	dir, err := snapshotsDir()
	if err != nil {
		return err
	}
	for _, s := range snaps[:len(snaps)-maxSnapshots] {
		if err := os.Remove(filepath.Join(dir, s.Name)); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "warn: prune %s: %v\n", s.Name, err)
		}
	}
	return nil
}

// sameCwds reports whether two unique-sorted cwd lists describe the same set.
func sameCwds(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// diffCwds returns dirs added and removed going from prev to cur.
func diffCwds(prev, cur []string) (added, removed []string) {
	prevSet := make(map[string]struct{}, len(prev))
	for _, c := range prev {
		prevSet[c] = struct{}{}
	}
	curSet := make(map[string]struct{}, len(cur))
	for _, c := range cur {
		curSet[c] = struct{}{}
	}
	for _, c := range cur {
		if _, ok := prevSet[c]; !ok {
			added = append(added, c)
		}
	}
	for _, c := range prev {
		if _, ok := curSet[c]; !ok {
			removed = append(removed, c)
		}
	}
	return added, removed
}
