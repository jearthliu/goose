package main

import (
	"fmt"
	"sync"
)

// MigrationLock prevents concurrent migrations via a mutex guard.
// Without this, two concurrent migration attempts could interleave
// schema changes, corrupting the database state.
type MigrationLock struct {
	mu       sync.Mutex
	lockedBy string
}

// TryLock attempts to acquire the migration lock. Returns true if
// acquired, false if another migration is already in progress.
func (m *MigrationLock) TryLock(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.lockedBy != "" {
		return false
	}
	m.lockedBy = id
	return true
}

// Unlock releases the migration lock.
func (m *MigrationLock) Unlock(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.lockedBy == id {
		m.lockedBy = ""
	}
}

// RunMigration executes a migration safely by acquiring the lock first.
func RunMigration(lock *MigrationLock, id string, fn func() error) error {
	if !lock.TryLock(id) {
		return fmt.Errorf("migration already in progress by %s", lock.lockedBy)
	}
	defer lock.Unlock(id)
	return fn()
}

func main() {
	fmt.Println("Hello, Bounty Hunter!")
}
