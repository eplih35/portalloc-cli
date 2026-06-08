package main

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestParseRange(t *testing.T) {
	low, high, err := ParseRange("9000-9100")
	if err != nil {
		t.Fatal(err)
	}
	if low != 9000 || high != 9100 {
		t.Fatalf("got %d-%d", low, high)
	}
	if _, _, err := ParseRange("9100-9000"); err == nil {
		t.Fatal("expected reversed range error")
	}
}

func newTestAllocator(t *testing.T, low, high int, lease time.Duration) *Allocator {
	t.Helper()
	a, err := NewAllocator(low, high, lease, filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.probe = func(int) bool { return true }
	return a
}

func TestReserveSkipsBusyAndReserved(t *testing.T) {
	a := newTestAllocator(t, 9000, 9002, time.Hour)
	a.probe = func(port int) bool { return port != 9001 }
	first, err := a.Reserve("first")
	if err != nil {
		t.Fatal(err)
	}
	if first.Port != 9000 {
		t.Fatalf("first port %d", first.Port)
	}
	second, err := a.Reserve("")
	if err != nil {
		t.Fatal(err)
	}
	if second.Port != 9002 {
		t.Fatalf("second port %d", second.Port)
	}
	if _, err := a.Reserve(""); !errors.Is(err, ErrNoPorts) {
		t.Fatalf("expected ErrNoPorts, got %v", err)
	}
}

func TestExpiryReclaimsPort(t *testing.T) {
	a := newTestAllocator(t, 9000, 9000, time.Minute)
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	a.now = func() time.Time { return base }
	if _, err := a.Reserve(""); err != nil {
		t.Fatal(err)
	}
	a.now = func() time.Time { return base.Add(2 * time.Minute) }
	if items := a.List(); len(items) != 0 {
		t.Fatalf("expected expired list, got %v", items)
	}
	if _, err := a.Reserve(""); err != nil {
		t.Fatal(err)
	}
}

func TestReleasePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	a, err := NewAllocator(9000, 9000, time.Hour, path)
	if err != nil {
		t.Fatal(err)
	}
	a.probe = func(int) bool { return true }
	if _, err := a.Reserve(""); err != nil {
		t.Fatal(err)
	}
	if err := a.Release(9000); err != nil {
		t.Fatal(err)
	}
	b, err := NewAllocator(9000, 9000, time.Hour, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.List()) != 0 {
		t.Fatal("released port came back")
	}
}
