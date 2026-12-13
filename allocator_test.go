package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestParseRange(t *testing.T) {
	low, high, err := ParseRange("9000-9100")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if low != 9000 || high != 9100 {
		t.Fatalf("got %d-%d", low, high)
	}
	if _, _, err := ParseRange("9100-9000"); err == nil {
		t.Fatal("expected inverted range to fail")
	}
	if _, _, err := ParseRange("70000-70010"); err == nil {
		t.Fatal("expected out of bounds range to fail")
	}
}

func TestParseTTLRejectsZero(t *testing.T) {
	if _, err := ParseTTL("0s"); err == nil {
		t.Fatal("expected zero lease to fail")
	}
	if ttl, err := ParseTTL("90s"); err != nil || ttl != 90*time.Second {
		t.Fatalf("got %v, %v", ttl, err)
	}
}

func TestAllocatePicksLowestFree(t *testing.T) {
	now := time.Unix(1700000000, 0)
	leases := map[int]Lease{}
	first, err := Allocate(leases, 9000, 9002, "build", time.Minute, now)
	if err != nil || first.Port != 9000 {
		t.Fatalf("first lease: %v %v", first, err)
	}
	second, err := Allocate(leases, 9000, 9002, "build", time.Minute, now)
	if err != nil || second.Port != 9001 {
		t.Fatalf("second lease: %v %v", second, err)
	}
}

func TestAllocateRecyclesExpired(t *testing.T) {
	start := time.Unix(1700000000, 0)
	leases := map[int]Lease{9000: {Port: 9000, Owner: "old", Expires: start.Add(time.Second)}}
	lease, err := Allocate(leases, 9000, 9000, "new", time.Minute, start.Add(time.Minute))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lease.Owner != "new" {
		t.Fatalf("expected recycled lease, got %q", lease.Owner)
	}
}

func TestAllocateExhausted(t *testing.T) {
	now := time.Unix(1700000000, 0)
	leases := map[int]Lease{}
	for i := 0; i < 2; i++ {
		if _, err := Allocate(leases, 9000, 9001, "build", time.Minute, now); err != nil {
			t.Fatalf("allocation %d: %v", i, err)
		}
	}
	if _, err := Allocate(leases, 9000, 9001, "build", time.Minute, now); err != ErrNoPortAvailable {
		t.Fatalf("expected ErrNoPortAvailable, got %v", err)
	}
}

func TestReleaseChecksOwner(t *testing.T) {
	now := time.Unix(1700000000, 0)
	leases := map[int]Lease{9000: {Port: 9000, Owner: "alice", Expires: now.Add(time.Minute)}}
	if err := Release(leases, 9000, "bob", now); err != ErrNotOwner {
		t.Fatalf("expected ErrNotOwner, got %v", err)
	}
	if err := Release(leases, 9000, "alice", now); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(leases) != 0 {
		t.Fatalf("expected empty lease map, got %d", len(leases))
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "leases.tsv")
	now := time.Unix(1700000000, 0)
	leases := map[int]Lease{
		9000: {Port: 9000, Owner: "build", Expires: now.Add(time.Minute)},
		9001: {Port: 9001, Owner: "deploy", Expires: now.Add(2 * time.Minute)},
	}
	if err := Save(path, leases); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(loaded) != 2 || loaded[9001].Owner != "deploy" {
		t.Fatalf("unexpected state: %+v", loaded)
	}
}

func TestLoadMissingFile(t *testing.T) {
	leases, err := Load(filepath.Join(t.TempDir(), "absent.tsv"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(leases) != 0 {
		t.Fatalf("expected empty state, got %d", len(leases))
	}
}

func TestActiveSkipsExpired(t *testing.T) {
	now := time.Unix(1700000000, 0)
	leases := map[int]Lease{
		9000: {Port: 9000, Owner: "build", Expires: now.Add(-time.Second)},
		9001: {Port: 9001, Owner: "build", Expires: now.Add(time.Minute)},
	}
	active := Active(leases, now)
	if len(active) != 1 || active[0].Port != 9001 {
		t.Fatalf("unexpected active set: %+v", active)
	}
}
