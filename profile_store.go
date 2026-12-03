package core

import (
	"context"
	"errors"
)

// ErrProfileNotFound is returned by a ProfileStore when no profile exists.
var ErrProfileNotFound = errors.New("profile not found")

// Profile is an opaque, versioned persistence payload. M2 stores a small typed
// DeviceProfile JSON document inside Data; applications own the storage adapter
// and must protect its anonymous identifiers at rest.
type Profile struct {
	SchemaVersion uint16
	Data          []byte
}

// ProfileStore is the persistence boundary for the active anonymous profile.
// Implementations MUST honor context cancellation, make Save atomic, be safe
// for concurrent use, and return a caller-owned Load snapshot: mutable slices
// must not share backing storage with the Store's internal state. Client also
// clones Load results defensively, but that does not relax this Store contract.
type ProfileStore interface {
	Load(ctx context.Context) (Profile, error)
	Save(ctx context.Context, profile Profile) error
	Delete(ctx context.Context) error
}

// cloneProfile returns a byte-for-byte snapshot while preserving nil versus
// non-nil empty payloads. Callers and stores never share the input backing
// array across a Client.SaveProfile call or Client.LoadProfile return.
func cloneProfile(profile Profile) Profile {
	if profile.Data != nil {
		data := make([]byte, len(profile.Data))
		copy(data, profile.Data)
		profile.Data = data
	}
	return profile
}
