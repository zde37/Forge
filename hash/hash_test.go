package hash

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewHasher(t *testing.T) {
	algorithms := []Algorithm{
		AlgorithmSHA256,
		AlgorithmSHA512,
		AlgorithmSHA3_256,
		AlgorithmSHA3_512,
		AlgorithmBlake2b256,
		AlgorithmBlake2b512,
		AlgorithmBlake2s256,
		AlgorithmKeccak256,
	}

	for _, algo := range algorithms {
		t.Run(string(algo), func(t *testing.T) {
			hasher, err := NewHasher(algo)
			require.NoError(t, err, "NewHasher(%s) failed", algo)
			require.NotNil(t, hasher, "NewHasher returned nil")

			assert.Equal(t, string(algo), hasher.GetAlgorithm(), "Algorithm mismatch")
			assert.NotZero(t, hasher.GetHashSize(), "Hash size should not be zero")
			assert.True(t, hasher.IsSecure(), "All supported algorithms should be secure")
		})
	}
}

func TestNewHasherInvalidAlgorithm(t *testing.T) {
	_, err := NewHasher("INVALID")
	assert.Error(t, err, "Expected error for invalid algorithm")
	assert.Contains(t, err.Error(), "unsupported", "Error message should contain 'unsupported'")
}

func TestHashSHA256(t *testing.T) {
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err, "NewHasher failed")

	data := []byte("Hello, World!")
	hash, err := hasher.Hash(data)
	require.NoError(t, err, "Hash failed")

	assert.Len(t, hash, 32, "Expected SHA-256 hash to be 32 bytes")
	assert.NotEmpty(t, hash, "Hash should not be empty")
}

func TestHashDeterministic(t *testing.T) {
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)
	data := []byte("test data")

	hash1, err := hasher.Hash(data)
	require.NoError(t, err)
	hash2, err := hasher.Hash(data)
	require.NoError(t, err)

	assert.Equal(t, hash1, hash2, "Hash should be deterministic - same input should produce same output")
}

func TestHashDifferentInputs(t *testing.T) {
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)

	hash1, err := hasher.Hash([]byte("data1"))
	require.NoError(t, err)
	hash2, err := hasher.Hash([]byte("data2"))
	require.NoError(t, err)

	assert.NotEqual(t, hash1, hash2, "Different inputs should produce different hashes")
}

func TestHashMultiple(t *testing.T) {
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)

	data1 := []byte("Hello")
	data2 := []byte(", ")
	data3 := []byte("World!")

	hash, err := hasher.HashMultiple(data1, data2, data3)
	require.NoError(t, err, "HashMultiple failed")
	assert.NotEmpty(t, hash, "Hash should not be empty")

	// Verify it's the same as concatenating and hashing
	combined := append(append(data1, data2...), data3...)
	expectedHash, err := hasher.Hash(combined)
	require.NoError(t, err)

	assert.Equal(t, expectedHash, hash, "HashMultiple should produce same result as hashing concatenated data")
}

func TestGetHashSize(t *testing.T) {
	tests := []struct {
		algorithm    Algorithm
		expectedSize int
	}{
		{AlgorithmSHA256, 32},
		{AlgorithmSHA512, 64},
		{AlgorithmSHA3_256, 32},
		{AlgorithmSHA3_512, 64},
		{AlgorithmBlake2b256, 32},
		{AlgorithmBlake2b512, 64},
		{AlgorithmBlake2s256, 32},
		{AlgorithmKeccak256, 32},
	}

	for _, tt := range tests {
		t.Run(string(tt.algorithm), func(t *testing.T) {
			hasher, err := NewHasher(tt.algorithm)
			require.NoError(t, err)
			size := hasher.GetHashSize()

			assert.Equal(t, tt.expectedSize, size, "Hash size mismatch")

			// Verify actual hash matches size
			hash, err := hasher.Hash([]byte("test"))
			require.NoError(t, err)
			assert.Len(t, hash, size, "Actual hash size doesn't match GetHashSize()")
		})
	}
}

func TestReset(t *testing.T) {
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)

	data := []byte("test data")
	hash1, err := hasher.Hash(data)
	require.NoError(t, err)

	hasher.Reset()

	hash2, err := hasher.Hash(data)
	require.NoError(t, err)

	assert.Equal(t, hash1, hash2, "Reset should allow same hash to be computed again")
}

func TestClone(t *testing.T) {
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)
	cloned := hasher.Clone()

	require.NotNil(t, cloned, "Clone returned nil")
	assert.Equal(t, hasher.GetAlgorithm(), cloned.GetAlgorithm(), "Cloned hasher should have same algorithm")
	assert.Equal(t, hasher.GetHashSize(), cloned.GetHashSize(), "Cloned hasher should have same hash size")

	// Verify both produce same hash
	data := []byte("test data")
	hash1, err := hasher.Hash(data)
	require.NoError(t, err)
	hash2, err := cloned.Hash(data)
	require.NoError(t, err)

	assert.Equal(t, hash1, hash2, "Cloned hasher should produce same hash")
}

func TestNewFactory(t *testing.T) {
	factory := NewFactory()

	require.NotNil(t, factory, "NewFactory returned nil")
}

func TestFactoryCreateHasher(t *testing.T) {
	factory := NewFactory()

	hasher, err := factory.CreateHasher(AlgorithmSHA256)
	require.NoError(t, err, "CreateHasher failed")
	require.NotNil(t, hasher, "CreateHasher returned nil")
	assert.Equal(t, string(AlgorithmSHA256), hasher.GetAlgorithm(), "CreateHasher returned hasher with wrong algorithm")
}

func TestFactoryCreateSHA256(t *testing.T) {
	factory := NewFactory()
	hasher, err := factory.CreateSHA256()

	require.NoError(t, err, "CreateSHA256 should not return error")
	require.NotNil(t, hasher, "CreateSHA256 should return non-nil hasher")
	assert.Equal(t, string(AlgorithmSHA256), hasher.GetAlgorithm(), "CreateSHA256 should return SHA-256 hasher")
	assert.Equal(t, 32, hasher.GetHashSize(), "CreateSHA256 should return hasher with 32-byte hash")
}

func TestFactoryCreateSHA3(t *testing.T) {
	factory := NewFactory()
	hasher, err := factory.CreateSHA3()

	require.NoError(t, err, "CreateSHA3 should not return error")
	require.NotNil(t, hasher, "CreateSHA3 should return non-nil hasher")
	assert.Equal(t, string(AlgorithmSHA3_256), hasher.GetAlgorithm(), "CreateSHA3 should return SHA3-256 hasher")
	assert.Equal(t, 32, hasher.GetHashSize(), "CreateSHA3 should return hasher with 32-byte hash")
}

func TestFactoryCreateBlake2b(t *testing.T) {
	factory := NewFactory()
	hasher, err := factory.CreateBlake2b()

	require.NoError(t, err, "CreateBlake2b should not return error")
	require.NotNil(t, hasher, "CreateBlake2b should return non-nil hasher")
	assert.Equal(t, string(AlgorithmBlake2b256), hasher.GetAlgorithm(), "CreateBlake2b should return Blake2b-256 hasher")
	assert.Equal(t, 32, hasher.GetHashSize(), "CreateBlake2b should return hasher with 32-byte hash")
}

func TestFactoryCreateKeccak256(t *testing.T) {
	factory := NewFactory()
	hasher, err := factory.CreateKeccak256()

	require.NoError(t, err, "CreateKeccak256 should not return error")
	require.NotNil(t, hasher, "CreateKeccak256 should return non-nil hasher")
	assert.Equal(t, string(AlgorithmKeccak256), hasher.GetAlgorithm(), "CreateKeccak256 should return Keccak-256 hasher")
	assert.Equal(t, 32, hasher.GetHashSize(), "CreateKeccak256 should return hasher with 32-byte hash")
}

func TestDoubleHash(t *testing.T) {
	data := []byte("test data")

	hash, err := DoubleHash(AlgorithmSHA256, data)
	require.NoError(t, err, "DoubleHash failed")
	assert.NotEmpty(t, hash, "Double hash should not be empty")

	// Verify it's actually a double hash
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)
	firstHash, err := hasher.Hash(data)
	require.NoError(t, err)
	secondHash, err := hasher.Hash(firstHash)
	require.NoError(t, err)

	assert.Equal(t, secondHash, hash, "DoubleHash should hash twice")
}

func TestQuickHash(t *testing.T) {
	data := []byte("test data")

	hash, err := QuickHash(AlgorithmSHA256, data)
	require.NoError(t, err, "QuickHash failed")
	assert.NotEmpty(t, hash, "Quick hash should not be empty")

	// Verify it produces same result as NewHasher + Hash
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)
	expectedHash, err := hasher.Hash(data)
	require.NoError(t, err)

	assert.Equal(t, expectedHash, hash, "QuickHash should produce same result as regular Hash")
}

func TestHashWithSHA256(t *testing.T) {
	data := []byte("test data")
	hash := HashWithSHA256(data)

	assert.Len(t, hash, 32, "Expected 32-byte hash")
	assert.NotEmpty(t, hash, "Hash should not be empty")
}

func TestHashWithSHA512(t *testing.T) {
	data := []byte("test data")
	hash := HashWithSHA512(data)

	assert.Len(t, hash, 64, "Expected 64-byte hash")
	assert.NotEmpty(t, hash, "Hash should not be empty")
}

func TestCompareHash(t *testing.T) {
	hash1 := []byte{0x01, 0x02, 0x03}
	hash2 := []byte{0x01, 0x02, 0x03}
	hash3 := []byte{0x04, 0x05, 0x06}

	assert.True(t, CompareHash(hash1, hash2), "Equal hashes should compare as true")
	assert.False(t, CompareHash(hash1, hash3), "Different hashes should compare as false")
}

func TestIsValidHash(t *testing.T) {
	// Hash less than target - valid
	hashValue := []byte{0x00, 0x01, 0x02}
	target := []byte{0x00, 0x02, 0x00}

	assert.True(t, IsValidHash(hashValue, target), "Hash less than target should be valid")

	// Hash equal to target - valid
	hashValue2 := []byte{0x00, 0x02, 0x00}
	assert.True(t, IsValidHash(hashValue2, target), "Hash equal to target should be valid")

	// Hash greater than target - invalid
	hashValue3 := []byte{0x00, 0x03, 0x00}
	assert.False(t, IsValidHash(hashValue3, target), "Hash greater than target should be invalid")

	// Different lengths - invalid
	hashValue4 := []byte{0x00, 0x01}
	target2 := []byte{0x00, 0x02, 0x00}
	assert.False(t, IsValidHash(hashValue4, target2), "Hash with different length should be invalid")
}

func TestCalculateTarget(t *testing.T) {
	hashSize := 32

	// Difficulty 0 should give maximum target (all 0xFF)
	target0 := CalculateTarget(0, hashSize)
	assert.Len(t, target0, hashSize, "Expected target size %d", hashSize)

	for _, b := range target0 {
		assert.Equal(t, byte(0xFF), b, "Difficulty 0 should produce all 0xFF target")
	}

	// Higher difficulty should give lower target
	target8 := CalculateTarget(8, hashSize)
	assert.Len(t, target8, hashSize, "Expected target size %d", hashSize)

	// First byte should be 0 for difficulty 8
	assert.Equal(t, byte(0x00), target8[0], "Difficulty 8 should have at least one leading zero byte")

	// Target with higher difficulty should be less than lower difficulty
	target16 := CalculateTarget(16, hashSize)
	assert.Less(t, bytes.Compare(target16, target8), 0, "Higher difficulty should produce lower target")
}

func TestCountLeadingZeros(t *testing.T) {
	tests := []struct {
		name          string
		hash          []byte
		expectedZeros int
	}{
		{
			name:          "no leading zeros",
			hash:          []byte{0xFF, 0xFF},
			expectedZeros: 0,
		},
		{
			name:          "one zero byte",
			hash:          []byte{0x00, 0xFF},
			expectedZeros: 8,
		},
		{
			name:          "two zero bytes",
			hash:          []byte{0x00, 0x00, 0xFF},
			expectedZeros: 16,
		},
		{
			name:          "partial zero bits",
			hash:          []byte{0x0F, 0xFF},
			expectedZeros: 4,
		},
		{
			name:          "all zeros",
			hash:          []byte{0x00, 0x00, 0x00},
			expectedZeros: 24,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			zeros := CountLeadingZeros(tt.hash)
			assert.Equal(t, tt.expectedZeros, zeros, "Leading zeros count mismatch")
		})
	}
}

func TestGetDifficultyFromHash(t *testing.T) {
	// Hash with 8 leading zero bits
	hash1 := []byte{0x00, 0xFF, 0xFF}
	difficulty1 := GetDifficultyFromHash(hash1)
	assert.Equal(t, uint64(8), difficulty1, "Expected difficulty 8")

	// Hash with 16 leading zero bits
	hash2 := []byte{0x00, 0x00, 0xFF}
	difficulty2 := GetDifficultyFromHash(hash2)
	assert.Equal(t, uint64(16), difficulty2, "Expected difficulty 16")

	// Hash with no leading zeros
	hash3 := []byte{0xFF, 0xFF, 0xFF}
	difficulty3 := GetDifficultyFromHash(hash3)
	assert.Equal(t, uint64(0), difficulty3, "Expected difficulty 0")
}

func TestMeetsTargetDifficulty(t *testing.T) {
	// Hash with 8 leading zeros meets difficulty 8
	hash1 := []byte{0x00, 0xFF, 0xFF}
	assert.True(t, MeetsTargetDifficulty(hash1, 8), "Hash should meet difficulty 8")

	// Hash with 8 leading zeros doesn't meet difficulty 16
	assert.False(t, MeetsTargetDifficulty(hash1, 16), "Hash should not meet difficulty 16")

	// Hash with 16 leading zeros meets difficulty 8
	hash2 := []byte{0x00, 0x00, 0xFF}
	assert.True(t, MeetsTargetDifficulty(hash2, 8), "Hash should meet lower difficulty")
}

func TestHashToHex(t *testing.T) {
	hash := []byte{0x01, 0x23, 0xAB, 0xCD}
	hex := HashToHex(hash)

	expected := "0123abcd"
	assert.Equal(t, expected, hex, "Hex string mismatch")
}

func TestHexToHash(t *testing.T) {
	hex := "0123abcd"
	hash, err := HexToHash(hex)
	require.NoError(t, err, "HexToHash failed")

	expected := []byte{0x01, 0x23, 0xAB, 0xCD}
	assert.Equal(t, expected, hash, "Hash mismatch")
}

func TestHexToHashInvalid(t *testing.T) {
	_, err := HexToHash("invalid")
	assert.Error(t, err, "Expected error for invalid hex string")
}

func TestHashToHexRoundTrip(t *testing.T) {
	original := []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0}

	hex := HashToHex(original)
	recovered, err := HexToHash(hex)
	require.NoError(t, err, "HexToHash failed")

	assert.Equal(t, original, recovered, "Round trip conversion failed")
}

func TestAlgorithmConstants(t *testing.T) {
	algorithms := []Algorithm{
		AlgorithmSHA256,
		AlgorithmSHA512,
		AlgorithmSHA3_256,
		AlgorithmSHA3_512,
		AlgorithmBlake2b256,
		AlgorithmBlake2b512,
		AlgorithmBlake2s256,
		AlgorithmKeccak256,
	}

	for _, algo := range algorithms {
		assert.NotEmpty(t, algo, "Algorithm constant should not be empty")
	}
}

func TestHashEmptyData(t *testing.T) {
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)
	hash, err := hasher.Hash([]byte{})
	require.NoError(t, err, "Hash failed")

	assert.NotEmpty(t, hash, "Hash of empty data should still produce a hash")
}

func TestHashMultipleEmptyData(t *testing.T) {
	hasher, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)
	hash, err := hasher.HashMultiple()
	require.NoError(t, err, "HashMultiple failed")

	assert.NotEmpty(t, hash, "Hash should not be empty even with no data")
}

func TestDifferentAlgorithmsDifferentHashes(t *testing.T) {
	data := []byte("test data")

	hasher1, err := NewHasher(AlgorithmSHA256)
	require.NoError(t, err)
	hash1, err := hasher1.Hash(data)
	require.NoError(t, err)

	hasher2, err := NewHasher(AlgorithmSHA3_256)
	require.NoError(t, err)
	hash2, err := hasher2.Hash(data)
	require.NoError(t, err)

	assert.NotEqual(t, hash1, hash2, "Different algorithms should produce different hashes")
}
