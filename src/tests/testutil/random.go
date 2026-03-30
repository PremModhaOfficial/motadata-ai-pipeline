//go:build testing

// Package testutil — deterministic random data generators.
// All generators use math/rand with an explicit seed so that the same seed
// always produces the same data. Every test that needs random data should
// create its own TestRand instance with a unique seed to avoid coupling.
// [traces-to: ALL]
package testutil

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// TestRand is a goroutine-safe deterministic random data generator.
// Create one per test with a unique seed via NewDeterministicRand.
type TestRand struct {
	mu  sync.Mutex
	rng *rand.Rand
}

// NewDeterministicRand returns a seeded TestRand. Same seed → same output.
func NewDeterministicRand(seed int64) *TestRand {
	//nolint:gosec // math/rand is intentional for test data generation
	return &TestRand{rng: rand.New(rand.NewSource(seed))}
}

// UUID returns a deterministic v4-formatted UUID string.
func (r *TestRand) UUID() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var b [16]byte
	r.rng.Read(b[:])
	// Set version 4 and variant bits
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%12x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// HexString returns a lowercase hex string of n characters.
func (r *TestRand) HexString(n int) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	const hexChars = "0123456789abcdef"
	result := make([]byte, n)
	for i := range result {
		result[i] = hexChars[r.rng.Intn(len(hexChars))]
	}
	return string(result)
}

// TenantID returns a deterministic tenant ID in the t_{8hex} pattern.
func (r *TestRand) TenantID() string {
	return fmt.Sprintf("t_%s", r.HexString(8))
}

// Email returns a deterministic test email address.
func (r *TestRand) Email() string {
	r.mu.Lock()
	n := r.rng.Intn(100000)
	r.mu.Unlock()
	return fmt.Sprintf("user%d@test.example.com", n)
}

// Name returns a deterministic full name.
func (r *TestRand) Name() string {
	firstNames := []string{"Alice", "Bob", "Carol", "Dave", "Eve", "Frank", "Grace", "Heidi"}
	lastNames := []string{"Smith", "Jones", "Brown", "Davis", "Miller", "Wilson", "Moore", "Taylor"}
	r.mu.Lock()
	first := firstNames[r.rng.Intn(len(firstNames))]
	last := lastNames[r.rng.Intn(len(lastNames))]
	r.mu.Unlock()
	return first + " " + last
}

// IPAddress returns a deterministic IP address string.
func (r *TestRand) IPAddress() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return fmt.Sprintf("192.168.%d.%d", r.rng.Intn(254)+1, r.rng.Intn(254)+1)
}

// URL returns a deterministic HTTPS URL.
func (r *TestRand) URL() string {
	r.mu.Lock()
	n := r.rng.Intn(10000)
	r.mu.Unlock()
	return fmt.Sprintf("https://example%d.test.com", n)
}

// PhoneNumber returns a deterministic phone number string.
func (r *TestRand) PhoneNumber() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return fmt.Sprintf("+1-555-%03d-%04d", r.rng.Intn(900)+100, r.rng.Intn(9000)+1000)
}

// String returns a random alphanumeric string of length n.
func (r *TestRand) String(n int) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, n)
	for i := range result {
		result[i] = charset[r.rng.Intn(len(charset))]
	}
	return string(result)
}

// DateInRange returns a deterministic time.Time between min and max.
func (r *TestRand) DateInRange(min, max time.Time) time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	diff := max.Unix() - min.Unix()
	if diff <= 0 {
		return min
	}
	offset := r.rng.Int63n(diff)
	return min.Add(time.Duration(offset) * time.Second)
}

// PastDate returns a deterministic time between daysAgo days ago and now.
func (r *TestRand) PastDate(daysAgo int) time.Time {
	now := time.Now().UTC()
	min := now.AddDate(0, 0, -daysAgo)
	return r.DateInRange(min, now)
}

// FutureDate returns a deterministic time between now and daysAhead days from now.
func (r *TestRand) FutureDate(daysAhead int) time.Time {
	now := time.Now().UTC()
	max := now.AddDate(0, 0, daysAhead)
	return r.DateInRange(now, max)
}

// ChooseString picks a deterministic element from a slice.
func (r *TestRand) ChooseString(choices []string) string {
	if len(choices) == 0 {
		return ""
	}
	r.mu.Lock()
	idx := r.rng.Intn(len(choices))
	r.mu.Unlock()
	return choices[idx]
}

// Int returns a random int in [0, n).
func (r *TestRand) Int(n int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rng.Intn(n)
}
