package main

import (
	"errors"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrNoPorts     = errors.New("no free port in range")
	ErrNotReserved = errors.New("port is not reserved")
)

type Reservation struct {
	Port       int       `json:"port"`
	LeaseUntil time.Time `json:"lease_until"`
	Note       string    `json:"note,omitempty"`
}

type Allocator struct {
	mu           sync.Mutex
	low, high    int
	lease        time.Duration
	statePath    string
	reservations map[int]Reservation
	now          func() time.Time
	probe        func(int) bool
}

func ParseRange(text string) (int, int, error) {
	parts := strings.Split(text, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("range must be low-high")
	}
	low, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("bad low port: %w", err)
	}
	high, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("bad high port: %w", err)
	}
	if low < 1 || high > 65535 || low > high {
		return 0, 0, fmt.Errorf("range must be 1-65535 and low <= high")
	}
	return low, high, nil
}

func NewAllocator(low, high int, lease time.Duration, statePath string) (*Allocator, error) {
	if low < 1 || high > 65535 || low > high {
		return nil, fmt.Errorf("invalid port range %d-%d", low, high)
	}
	if lease <= 0 {
		return nil, fmt.Errorf("lease must be positive")
	}
	st, err := LoadState(statePath)
	if err != nil {
		return nil, err
	}
	a := &Allocator{
		low:          low,
		high:         high,
		lease:        lease,
		statePath:    statePath,
		reservations: map[int]Reservation{},
		now:          time.Now,
		probe:        portFree,
	}
	for _, r := range st.Reservations {
		if r.Port >= low && r.Port <= high {
			a.reservations[r.Port] = r
		}
	}
	return a, nil
}

func portFree(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

func (a *Allocator) Reserve(note string) (Reservation, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	cleaned := a.cleanupLocked(now)
	for port := a.low; port <= a.high; port++ {
		if _, exists := a.reservations[port]; exists {
			continue
		}
		if !a.probe(port) {
			continue
		}
		res := Reservation{Port: port, LeaseUntil: now.Add(a.lease), Note: note}
		a.reservations[port] = res
		if err := a.saveLocked(); err != nil {
			delete(a.reservations, port)
			return Reservation{}, err
		}
		return res, nil
	}
	if cleaned {
		_ = a.saveLocked()
	}
	return Reservation{}, ErrNoPorts
}

func (a *Allocator) Release(port int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.reservations[port]; !ok {
		return ErrNotReserved
	}
	delete(a.reservations, port)
	return a.saveLocked()
}

func (a *Allocator) List() []Reservation {
	a.mu.Lock()
	defer a.mu.Unlock()
	cleaned := a.cleanupLocked(a.now())
	items := make([]Reservation, 0, len(a.reservations))
	for _, r := range a.reservations {
		items = append(items, r)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Port < items[j].Port })
	if cleaned {
		_ = a.saveLocked()
	}
	return items
}

func (a *Allocator) cleanupLocked(now time.Time) bool {
	changed := false
	for port, r := range a.reservations {
		if !r.LeaseUntil.After(now) {
			delete(a.reservations, port)
			changed = true
		}
	}
	return changed
}

func (a *Allocator) saveLocked() error {
	items := make([]Reservation, 0, len(a.reservations))
	for _, r := range a.reservations {
		items = append(items, r)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Port < items[j].Port })
	return SaveState(a.statePath, persistedState{Reservations: items})
}
