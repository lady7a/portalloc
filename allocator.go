package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Lease is a reservation of one local port by one owner until Expires.
type Lease struct {
	Port    int
	Owner   string
	Expires time.Time
}

// ErrNoPortAvailable signals that every port in the range is held.
var ErrNoPortAvailable = errors.New("no free port in range")

// ErrNotOwner is returned when a release names the wrong owner.
var ErrNotOwner = errors.New("lease owner does not match")

// ParseRange turns a spec like "9000-9100" into inclusive bounds.
func ParseRange(spec string) (int, int, error) {
	fields := strings.Split(strings.TrimSpace(spec), "-")
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("range %q should look like 9000-9100", spec)
	}
	low, err := strconv.Atoi(strings.TrimSpace(fields[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("range start: %w", err)
	}
	high, err := strconv.Atoi(strings.TrimSpace(fields[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("range end: %w", err)
	}
	if low < 1 || high > 65535 {
		return 0, 0, fmt.Errorf("range %d-%d is outside 1-65535", low, high)
	}
	if low > high {
		return 0, 0, fmt.Errorf("range start %d is above end %d", low, high)
	}
	return low, high, nil
}

// ParseTTL accepts Go duration strings such as "60s" or "10m".
func ParseTTL(spec string) (time.Duration, error) {
	ttl, err := time.ParseDuration(strings.TrimSpace(spec))
	if err != nil {
		return 0, fmt.Errorf("lease %q: %w", spec, err)
	}
	if ttl <= 0 {
		return 0, fmt.Errorf("lease %q must be positive", spec)
	}
	return ttl, nil
}

// pruneExpired drops every lease whose deadline has already passed.
func pruneExpired(leases map[int]Lease, now time.Time) {
	for port, lease := range leases {
		if !lease.Expires.After(now) {
			delete(leases, port)
		}
	}
}

// Allocate claims the lowest free port in the range for owner. Expired
// reservations are recycled before the search starts.
func Allocate(leases map[int]Lease, low, high int, owner string, ttl time.Duration, now time.Time) (Lease, error) {
	if strings.TrimSpace(owner) == "" {
		return Lease{}, errors.New("owner must not be empty")
	}
	pruneExpired(leases, now)
	for port := low; port <= high; port++ {
		if _, taken := leases[port]; taken {
			continue
		}
		lease := Lease{Port: port, Owner: owner, Expires: now.Add(ttl)}
		leases[port] = lease
		return lease, nil
	}
	return Lease{}, ErrNoPortAvailable
}

// Release frees a port when the caller owns the reservation. An expired
// lease is dropped even if the owner string differs.
func Release(leases map[int]Lease, port int, owner string, now time.Time) error {
	lease, ok := leases[port]
	if !ok {
		return fmt.Errorf("port %d has no reservation", port)
	}
	if lease.Owner != owner && lease.Expires.After(now) {
		return ErrNotOwner
	}
	delete(leases, port)
	return nil
}

// Active returns the leases still valid at now, ordered by port.
func Active(leases map[int]Lease, now time.Time) []Lease {
	out := make([]Lease, 0, len(leases))
	for _, lease := range leases {
		if lease.Expires.After(now) {
			out = append(out, lease)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Port < out[j].Port })
	return out
}
