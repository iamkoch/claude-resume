package main

import (
	"reflect"
	"testing"
	"time"
)

func TestSameCwds(t *testing.T) {
	cases := []struct {
		a, b []string
		want bool
	}{
		{[]string{"/a", "/b"}, []string{"/a", "/b"}, true},
		{[]string{"/a", "/b"}, []string{"/a", "/c"}, false},
		{[]string{"/a"}, []string{"/a", "/b"}, false},
		{nil, nil, true},
		{[]string{}, nil, true},
	}
	for _, c := range cases {
		if got := sameCwds(c.a, c.b); got != c.want {
			t.Errorf("sameCwds(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestDiffCwds(t *testing.T) {
	prev := []string{"/a", "/b", "/c"}
	cur := []string{"/b", "/c", "/d"}
	added, removed := diffCwds(prev, cur)
	if !reflect.DeepEqual(added, []string{"/d"}) {
		t.Errorf("added = %v, want [/d]", added)
	}
	if !reflect.DeepEqual(removed, []string{"/a"}) {
		t.Errorf("removed = %v, want [/a]", removed)
	}
}

func TestSnapshotNameTimeRoundtrip(t *testing.T) {
	orig := time.Date(2026, 7, 23, 14, 30, 0, 0, time.UTC)
	name := snapshotName(orig)
	if !isSnapshotName(name) {
		t.Fatalf("%q not recognised as a snapshot name", name)
	}
	got, err := parseSnapshotTime(name)
	if err != nil {
		t.Fatalf("parseSnapshotTime(%q): %v", name, err)
	}
	if !got.Equal(orig) {
		t.Fatalf("roundtrip time = %v, want %v", got, orig)
	}
}

func TestIsSnapshotName(t *testing.T) {
	cases := map[string]bool{
		"snap-20260723T143000Z.txt": true,
		"sessions.txt":              false,
		"queue.txt":                 false,
		"snap-.txt":                 false,
		"snap-x.json":               false,
	}
	for name, want := range cases {
		if got := isSnapshotName(name); got != want {
			t.Errorf("isSnapshotName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestListSnapshotsSortedAndRead(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	t1 := time.Date(2026, 7, 23, 14, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 7, 23, 14, 30, 0, 0, time.UTC)
	if _, err := writeSnapshot([]string{"/a", "/b"}, t2); err != nil {
		t.Fatal(err)
	}
	if _, err := writeSnapshot([]string{"/a"}, t1); err != nil {
		t.Fatal(err)
	}

	snaps, err := listSnapshots()
	if err != nil {
		t.Fatalf("listSnapshots: %v", err)
	}
	if len(snaps) != 2 {
		t.Fatalf("want 2 snapshots, got %d", len(snaps))
	}
	// Oldest first.
	if !snaps[0].Time.Equal(t1) || !snaps[1].Time.Equal(t2) {
		t.Fatalf("snapshots not sorted oldest-first: %v, %v", snaps[0].Time, snaps[1].Time)
	}
	if !reflect.DeepEqual(snaps[1].Cwds, []string{"/a", "/b"}) {
		t.Fatalf("newest cwds = %v, want [/a /b]", snaps[1].Cwds)
	}

	latest, err := latestSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if latest == nil || !latest.Time.Equal(t2) {
		t.Fatalf("latestSnapshot = %v, want t2", latest)
	}
}
