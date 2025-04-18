package hash

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
	"hash"

	"github.com/zde37/forge/interfaces"
	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/blake2s"
	"golang.org/x/crypto/sha3"
)

// Algorithm represents a hash algorithm type
type Algorithm string

const (
	// AlgorithmSHA256 represents the SHA-256 hash algorithm
	AlgorithmSHA256 Algorithm = "SHA256"

	// AlgorithmSHA512 represents the SHA-512 hash algorithm
	AlgorithmSHA512 Algorithm = "SHA512"

	// AlgorithmSHA3_256 represents the SHA3-256 hash algorithm
	AlgorithmSHA3_256 Algorithm = "SHA3-256"

	// AlgorithmSHA3_512 represents the SHA3-512 hash algorithm
	AlgorithmSHA3_512 Algorithm = "SHA3-512"

	// AlgorithmBlake2b256 represents the Blake2b-256 hash algorithm
	AlgorithmBlake2b256 Algorithm = "BLAKE2b-256"

	// AlgorithmBlake2b512 represents the Blake2b-512 hash algorithm
	AlgorithmBlake2b512 Algorithm = "BLAKE2b-512"

	// AlgorithmBlake2s256 represents the Blake2s-256 hash algorithm
	AlgorithmBlake2s256 Algorithm = "BLAKE2s-256"

	// AlgorithmKeccak256 represents the Keccak-256 hash algorithm (Ethereum style)
	AlgorithmKeccak256 Algorithm = "Keccak256"
)

// baseHasher implements the interfaces.Hasher interface
type baseHasher struct {
	algorithm Algorithm
	hasher    hash.Hash
	size      int
	isSecure  bool
}

// NewHasher creates a new hasher for the specified algorithm
func NewHasher(algorithm Algorithm) (interfaces.Hasher, error) {
	var h hash.Hash
	var size int
	var isSecure bool

	switch algorithm {
	case AlgorithmSHA256:
		h = sha256.New()
		size = sha256.Size
		isSecure = true

	case AlgorithmSHA512:
		h = sha512.New()
		size = sha512.Size
		isSecure = true

	case AlgorithmSHA3_256:
		h = sha3.New256()
		size = 32
		isSecure = true

	case AlgorithmSHA3_512:
		h = sha3.New512()
		size = 64
		isSecure = true

	case AlgorithmBlake2b256:
		hasher, err := blake2b.New256(nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create blake2b-256 hasher: %w", err)
		}
		h = hasher
		size = 32
		isSecure = true

	case AlgorithmBlake2b512:
		hasher, err := blake2b.New512(nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create blake2b-512 hasher: %w", err)
		}
		h = hasher
		size = 64
		isSecure = true

	case AlgorithmBlake2s256:
		hasher, err := blake2s.New256(nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create blake2s-256 hasher: %w", err)
		}
		h = hasher
		size = 32
		isSecure = true

	case AlgorithmKeccak256:
		h = sha3.NewLegacyKeccak256()
		size = 32
		isSecure = true

	default:
		return nil, fmt.Errorf("unsupported hash algorithm: %s", algorithm)
	}

	return &baseHasher{
		algorithm: algorithm,
		hasher:    h,
		size:      size,
		isSecure:  isSecure,
	}, nil
}

// Hash computes the hash of the given data
func (h *baseHasher) Hash(data []byte) ([]byte, error) {
	h.hasher.Reset()
	h.hasher.Write(data)
	return h.hasher.Sum(nil), nil
}

// HashMultiple computes the hash of multiple data pieces concatenated
func (h *baseHasher) HashMultiple(data ...[]byte) ([]byte, error) {
	h.hasher.Reset()
	for _, d := range data {
		h.hasher.Write(d)
	}
	return h.hasher.Sum(nil), nil
}

// GetAlgorithm returns the name of the hash algorithm
func (h *baseHasher) GetAlgorithm() string {
	return string(h.algorithm)
}

// GetHashSize returns the size of the hash in bytes
func (h *baseHasher) GetHashSize() int {
	return h.size
}

// IsSecure indicates if this hasher is cryptographically secure
func (h *baseHasher) IsSecure() bool {
	return h.isSecure
}

// Reset resets the hasher to its initial state
func (h *baseHasher) Reset() {
	h.hasher.Reset()
}

// Clone creates a copy of the hasher in its current state
func (h *baseHasher) Clone() interfaces.Hasher {
	newHasher, _ := NewHasher(h.algorithm)
	return newHasher
}

// Factory provides a hasher factory pattern
type Factory struct{}

// NewFactory creates a new hasher factory
func NewFactory() *Factory {
	return &Factory{}
}

// CreateHasher creates a hasher for the specified algorithm
func (f *Factory) CreateHasher(algorithm Algorithm) (interfaces.Hasher, error) {
	return NewHasher(algorithm)
}

// CreateSHA256 creates a SHA-256 hasher
func (f *Factory) CreateSHA256() interfaces.Hasher {
	h, _ := NewHasher(AlgorithmSHA256)
	return h
}

// CreateSHA3 creates a SHA3-256 hasher
func (f *Factory) CreateSHA3() interfaces.Hasher {
	h, _ := NewHasher(AlgorithmSHA3_256)
	return h
}

// CreateBlake2b creates a Blake2b-256 hasher
func (f *Factory) CreateBlake2b() interfaces.Hasher {
	h, _ := NewHasher(AlgorithmBlake2b256)
	return h
}

// CreateKeccak256 creates a Keccak-256 hasher
func (f *Factory) CreateKeccak256() interfaces.Hasher {
	h, _ := NewHasher(AlgorithmKeccak256)
	return h
}

// DoubleHash performs a double hash (hash of hash) - useful for some consensus algorithms
func DoubleHash(algorithm Algorithm, data []byte) ([]byte, error) {
	hasher, err := NewHasher(algorithm)
	if err != nil {
		return nil, err
	}

	firstHash, err := hasher.Hash(data)
	if err != nil {
		return nil, err
	}

	return hasher.Hash(firstHash)
}

// QuickHash provides a quick way to hash data with a specific algorithm
func QuickHash(algorithm Algorithm, data []byte) ([]byte, error) {
	hasher, err := NewHasher(algorithm)
	if err != nil {
		return nil, err
	}

	return hasher.Hash(data)
}

// HashWithSHA256 is a convenience function for SHA-256 hashing
func HashWithSHA256(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}

// HashWithSHA512 is a convenience function for SHA-512 hashing
func HashWithSHA512(data []byte) []byte {
	h := sha512.Sum512(data)
	return h[:]
}

// CompareHash compares two hashes and returns true if they are equal
func CompareHash(a, b []byte) bool {
	return bytes.Equal(a, b)
}

// IsValidHash checks if a hash meets a specific difficulty target
// The hash must be less than or equal to the target
func IsValidHash(hashValue, target []byte) bool {
	if len(hashValue) != len(target) {
		return false
	}

	for i := range hashValue {
		if hashValue[i] < target[i] {
			return true
		}
		if hashValue[i] > target[i] {
			return false
		}
	}

	return true
}

// CalculateTarget calculates the target hash value from a difficulty
// Higher difficulty means lower target value
func CalculateTarget(difficulty uint64, hashSize int) []byte {
	if difficulty == 0 {
		// Maximum target (easiest difficulty)
		target := make([]byte, hashSize)
		for i := range target {
			target[i] = 0xFF
		}
		return target
	}

	// Calculate target based on difficulty
	target := make([]byte, hashSize)

	// Set leading zeros based on difficulty
	leadingZeros := int(difficulty / 8)
	if leadingZeros > hashSize {
		leadingZeros = hashSize
	}

	// Fill remaining bytes
	for i := leadingZeros; i < hashSize; i++ {
		// Adjust value based on remaining difficulty
		remainingDiff := difficulty % 8
		if i == leadingZeros {
			target[i] = byte(0xFF >> remainingDiff)
		} else {
			target[i] = 0xFF
		}
	}

	return target
}

// CountLeadingZeros counts the number of leading zero bits in a hash
func CountLeadingZeros(hash []byte) int {
	zeros := 0

	for _, b := range hash {
		if b == 0 {
			zeros += 8
			continue
		}

		// Count leading zeros in this byte
		for i := 7; i >= 0; i-- {
			if (b & (1 << uint(i))) == 0 {
				zeros++
			} else {
				return zeros
			}
		}
	}

	return zeros
}

// GetDifficultyFromHash calculates the effective difficulty of a hash
// based on the number of leading zero bits
func GetDifficultyFromHash(hash []byte) uint64 {
	return uint64(CountLeadingZeros(hash))
}

// MeetsTargetDifficulty checks if a hash meets the required difficulty
func MeetsTargetDifficulty(hash []byte, difficulty uint64) bool {
	hashDifficulty := GetDifficultyFromHash(hash)
	return hashDifficulty >= difficulty
}

// HashToHex converts a hash to a hexadecimal string
func HashToHex(hash []byte) string {
	return fmt.Sprintf("%x", hash)
}

// HexToHash converts a hexadecimal string to a hash
func HexToHash(hex string) ([]byte, error) {
	hash := make([]byte, len(hex)/2)

	for i := 0; i < len(hex); i += 2 {
		var b byte
		_, err := fmt.Sscanf(hex[i:i+2], "%x", &b)
		if err != nil {
			return nil, fmt.Errorf("invalid hex string: %w", err)
		}
		hash[i/2] = b
	}

	return hash, nil
}
