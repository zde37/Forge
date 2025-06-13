package interfaces

// Hashable defines the interface for any data that can be hashed.
// This allows flexible hashing of different data types in the consensus mechanism.
type Hashable interface {
	// GetHashableBytes returns the byte representation for hashing.
	// The implementation must ensure consistent ordering of fields
	// to produce deterministic hashes.
	GetHashableBytes() ([]byte, error)

	// GetHashAlgorithm returns the preferred hash algorithm for this data.
	// Examples: "SHA256", "SHA3-256", "BLAKE2b", etc.
	// Returns empty string to use the default algorithm.
	GetHashAlgorithm() string

	// ComputeHash calculates and returns the hash of the data.
	// This may use caching to avoid recomputation.
	ComputeHash() ([]byte, error)

	// GetCachedHash returns the cached hash if available, nil otherwise.
	// This allows for performance optimization by avoiding recomputation.
	GetCachedHash() []byte

	// InvalidateCache clears any cached hash value.
	// Should be called when the underlying data changes.
	InvalidateCache()

	// Verify checks if a given hash matches this data's hash.
	Verify(hash []byte) (bool, error)
}

// Hasher defines the interface for hash function implementations.
// This allows pluggable hash algorithms in the consensus mechanism.
type Hasher interface {
	// Hash computes the hash of the given data
	Hash(data []byte) ([]byte, error)

	// HashMultiple computes the hash of multiple data pieces concatenated
	HashMultiple(data ...[]byte) ([]byte, error)

	// GetAlgorithm returns the name of the hash algorithm
	GetAlgorithm() string

	// GetHashSize returns the size of the hash in bytes
	GetHashSize() int

	// IsSecure indicates if this hasher is cryptographically secure
	IsSecure() bool

	// Reset resets the hasher to its initial state
	Reset()

	// Clone creates a copy of the hasher in its current state
	Clone() Hasher
}
