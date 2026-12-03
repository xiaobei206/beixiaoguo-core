package core

import (
	"context"
	"errors"
)

// ErrProfileNotFound is returned by a ProfileStore when no profile exists.
var ErrProfileNotFound = errors.New("profile not found")

// Profile is an opaque, versioned profile payload. Its concrete device fields
// and serialization format are intentionally deferred to the device milestone.
// This is only a storage boundary in M1; M2 must define the persisted field
// allowlist and secret-handling policy before real credentials are stored.
type Profile struct {
	SchemaVersion uint16
	Data          []byte
}

// ProfileStore is the persistence boundary for the active anonymous profile.
// Implementations must honor context cancellation, make Save atomic, and be
// safe for concurrent use. Load should return a caller-owned snapshot.
type ProfileStore interface {
	Load(ctx context.Context) (Profile, error)
	Save(ctx context.Context, profile Profile) error
	Delete(ctx context.Context) error
}
