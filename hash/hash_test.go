package hash

import (
	"bytes"
	"strings"
	"testing"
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
			if err != nil {
				t.Fatalf("NewHasher(%s) failed: %v", algo, err)
			}

			if hasher == nil {
				t.Fatal("NewHasher returned nil")
			}

			if hasher.GetAlgorithm() != string(algo) {
				t.Errorf("Expected algorithm %s, got %s", algo, hasher.GetAlgorithm())
			}

			if hasher.GetHashSize() == 0 {
				t.Error("Hash size should not be zero")
			}

			if !hasher.IsSecure() {
				t.Error("All supported algorithms should be secure")
			}
		})
	}
}

func TestNewHasherInvalidAlgorithm(t *testing.T) {
	_, err := NewHasher("INVALID")
	if err == nil {
		t.Error("Expected error for invalid algorithm")
	}

	if !strings.Contains(err.Error(), "unsupported") {
		t.Errorf("Expected 'unsupported' in error, got: %v", err)
	}
}

func TestHashSHA256(t *testing.T) {
	hasher, err := NewHasher(AlgorithmSHA256)
	if err != nil {
		t.Fatalf("NewHasher failed: %v", err)
	}

	data := []byte("Hello, World!")
	hash, err := hasher.Hash(data)
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}

	if len(hash) != 32 {
		t.Errorf("Expected SHA-256 hash to be 32 bytes, got %d", len(hash))
	}

	if len(hash) == 0 {
		t.Error("Hash should not be empty")
	}
}

func TestHashDeterministic(t *testing.T) {
	hasher, _ := NewHasher(AlgorithmSHA256)
	data := []byte("test data")

	hash1, _ := hasher.Hash(data)
	hash2, _ := hasher.Hash(data)

	if !bytes.Equal(hash1, hash2) {
		t.Error("Hash should be deterministic - same input should produce same output")
	}
}

func TestHashDifferentInputs(t *testing.T) {
	hasher, _ := NewHasher(AlgorithmSHA256)

	hash1, _ := hasher.Hash([]byte("data1"))
	hash2, _ := hasher.Hash([]byte("data2"))

	if bytes.Equal(hash1, hash2) {
		t.Error("Different inputs should produce different hashes")
	}
}

func TestHashMultiple(t *testing.T) {
	hasher, _ := NewHasher(AlgorithmSHA256)

	data1 := []byte("Hello")
	data2 := []byte(", ")
	data3 := []byte("World!")

	hash, err := hasher.HashMultiple(data1, data2, data3)
	if err != nil {
		t.Fatalf("HashMultiple failed: %v", err)
	}

	if len(hash) == 0 {
		t.Error("Hash should not be empty")
	}

	// Verify it's the same as concatenating and hashing
	combined := append(append(data1, data2...), data3...)
	expectedHash, _ := hasher.Hash(combined)

	if !bytes.Equal(hash, expectedHash) {
		t.Error("HashMultiple should produce same result as hashing concatenated data")
	}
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
			hasher, _ := NewHasher(tt.algorithm)
			size := hasher.GetHashSize()

			if size != tt.expectedSize {
				t.Errorf("Expected hash size %d, got %d", tt.expectedSize, size)
			}

			// Verify actual hash matches size
			hash, _ := hasher.Hash([]byte("test"))
			if len(hash) != size {
				t.Errorf("Actual hash size %d doesn't match GetHashSize() %d", len(hash), size)
			}
		})
	}
}

func TestReset(t *testing.T) {
	hasher, _ := NewHasher(AlgorithmSHA256)

	data := []byte("test data")
	hash1, _ := hasher.Hash(data)

	hasher.Reset()

	hash2, _ := hasher.Hash(data)

	if !bytes.Equal(hash1, hash2) {
		t.Error("Reset should allow same hash to be computed again")
	}
}

func TestClone(t *testing.T) {
	hasher, _ := NewHasher(AlgorithmSHA256)
	cloned := hasher.Clone()

	if cloned == nil {
		t.Fatal("Clone returned nil")
	}

	if cloned.GetAlgorithm() != hasher.GetAlgorithm() {
		t.Error("Cloned hasher should have same algorithm")
	}

	if cloned.GetHashSize() != hasher.GetHashSize() {
		t.Error("Cloned hasher should have same hash size")
	}

	// Verify both produce same hash
	data := []byte("test data")
	hash1, _ := hasher.Hash(data)
	hash2, _ := cloned.Hash(data)

	if !bytes.Equal(hash1, hash2) {
		t.Error("Cloned hasher should produce same hash")
	}
}

func TestNewFactory(t *testing.T) {
	factory := NewFactory()

	if factory == nil {
		t.Fatal("NewFactory returned nil")
	}
}

func TestFactoryCreateHasher(t *testing.T) {
	factory := NewFactory()

	hasher, err := factory.CreateHasher(AlgorithmSHA256)
	if err != nil {
		t.Fatalf("CreateHasher failed: %v", err)
	}

	if hasher == nil {
		t.Fatal("CreateHasher returned nil")
	}

	if hasher.GetAlgorithm() != string(AlgorithmSHA256) {
		t.Error("CreateHasher returned hasher with wrong algorithm")
	}
}

func TestFactoryCreateSHA256(t *testing.T) {
	factory := NewFactory()
	hasher := factory.CreateSHA256()

	if hasher == nil {
		t.Fatal("CreateSHA256 returned nil")
	}

	if hasher.GetAlgorithm() != string(AlgorithmSHA256) {
		t.Error("CreateSHA256 should return SHA-256 hasher")
	}

	if hasher.GetHashSize() != 32 {
		t.Error("CreateSHA256 should return hasher with 32-byte hash")
	}
}

func TestFactoryCreateSHA3(t *testing.T) {
	factory := NewFactory()
	hasher := factory.CreateSHA3()

	if hasher == nil {
		t.Fatal("CreateSHA3 returned nil")
	}

	if hasher.GetAlgorithm() != string(AlgorithmSHA3_256) {
		t.Error("CreateSHA3 should return SHA3-256 hasher")
	}

	if hasher.GetHashSize() != 32 {
		t.Error("CreateSHA3 should return hasher with 32-byte hash")
	}
}

func TestFactoryCreateBlake2b(t *testing.T) {
	factory := NewFactory()
	hasher := factory.CreateBlake2b()

	if hasher == nil {
		t.Fatal("CreateBlake2b returned nil")
	}

	if hasher.GetAlgorithm() != string(AlgorithmBlake2b256) {
		t.Error("CreateBlake2b should return Blake2b-256 hasher")
	}

	if hasher.GetHashSize() != 32 {
		t.Error("CreateBlake2b should return hasher with 32-byte hash")
	}
}

func TestFactoryCreateKeccak256(t *testing.T) {
	factory := NewFactory()
	hasher := factory.CreateKeccak256()

	if hasher == nil {
		t.Fatal("CreateKeccak256 returned nil")
	}

	if hasher.GetAlgorithm() != string(AlgorithmKeccak256) {
		t.Error("CreateKeccak256 should return Keccak-256 hasher")
	}

	if hasher.GetHashSize() != 32 {
		t.Error("CreateKeccak256 should return hasher with 32-byte hash")
	}
}

func TestDoubleHash(t *testing.T) {
	data := []byte("test data")

	hash, err := DoubleHash(AlgorithmSHA256, data)
	if err != nil {
		t.Fatalf("DoubleHash failed: %v", err)
	}

	if len(hash) == 0 {
		t.Error("Double hash should not be empty")
	}

	// Verify it's actually a double hash
	hasher, _ := NewHasher(AlgorithmSHA256)
	firstHash, _ := hasher.Hash(data)
	secondHash, _ := hasher.Hash(firstHash)

	if !bytes.Equal(hash, secondHash) {
		t.Error("DoubleHash should hash twice")
	}
}

func TestQuickHash(t *testing.T) {
	data := []byte("test data")

	hash, err := QuickHash(AlgorithmSHA256, data)
	if err != nil {
		t.Fatalf("QuickHash failed: %v", err)
	}

	if len(hash) == 0 {
		t.Error("Quick hash should not be empty")
	}

	// Verify it produces same result as NewHasher + Hash
	hasher, _ := NewHasher(AlgorithmSHA256)
	expectedHash, _ := hasher.Hash(data)

	if !bytes.Equal(hash, expectedHash) {
		t.Error("QuickHash should produce same result as regular Hash")
	}
}

func TestHashWithSHA256(t *testing.T) {
	data := []byte("test data")
	hash := HashWithSHA256(data)

	if len(hash) != 32 {
		t.Errorf("Expected 32-byte hash, got %d", len(hash))
	}

	if len(hash) == 0 {
		t.Error("Hash should not be empty")
	}
}

func TestHashWithSHA512(t *testing.T) {
	data := []byte("test data")
	hash := HashWithSHA512(data)

	if len(hash) != 64 {
		t.Errorf("Expected 64-byte hash, got %d", len(hash))
	}

	if len(hash) == 0 {
		t.Error("Hash should not be empty")
	}
}

func TestCompareHash(t *testing.T) {
	hash1 := []byte{0x01, 0x02, 0x03}
	hash2 := []byte{0x01, 0x02, 0x03}
	hash3 := []byte{0x04, 0x05, 0x06}

	if !CompareHash(hash1, hash2) {
		t.Error("Equal hashes should compare as true")
	}

	if CompareHash(hash1, hash3) {
		t.Error("Different hashes should compare as false")
	}
}

func TestIsValidHash(t *testing.T) {
	// Hash less than target - valid
	hashValue := []byte{0x00, 0x01, 0x02}
	target := []byte{0x00, 0x02, 0x00}

	if !IsValidHash(hashValue, target) {
		t.Error("Hash less than target should be valid")
	}

	// Hash equal to target - valid
	hashValue2 := []byte{0x00, 0x02, 0x00}
	if !IsValidHash(hashValue2, target) {
		t.Error("Hash equal to target should be valid")
	}

	// Hash greater than target - invalid
	hashValue3 := []byte{0x00, 0x03, 0x00}
	if IsValidHash(hashValue3, target) {
		t.Error("Hash greater than target should be invalid")
	}

	// Different lengths - invalid
	hashValue4 := []byte{0x00, 0x01}
	target2 := []byte{0x00, 0x02, 0x00}
	if IsValidHash(hashValue4, target2) {
		t.Error("Hash with different length should be invalid")
	}
}

func TestCalculateTarget(t *testing.T) {
	hashSize := 32

	// Difficulty 0 should give maximum target (all 0xFF)
	target0 := CalculateTarget(0, hashSize)
	if len(target0) != hashSize {
		t.Errorf("Expected target size %d, got %d", hashSize, len(target0))
	}

	for _, b := range target0 {
		if b != 0xFF {
			t.Error("Difficulty 0 should produce all 0xFF target")
			break
		}
	}

	// Higher difficulty should give lower target
	target8 := CalculateTarget(8, hashSize)
	if len(target8) != hashSize {
		t.Errorf("Expected target size %d, got %d", hashSize, len(target8))
	}

	// First byte should be 0 for difficulty 8
	if target8[0] != 0x00 {
		t.Error("Difficulty 8 should have at least one leading zero byte")
	}

	// Target with higher difficulty should be less than lower difficulty
	target16 := CalculateTarget(16, hashSize)
	if bytes.Compare(target16, target8) >= 0 {
		t.Error("Higher difficulty should produce lower target")
	}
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
			if zeros != tt.expectedZeros {
				t.Errorf("Expected %d leading zeros, got %d", tt.expectedZeros, zeros)
			}
		})
	}
}

func TestGetDifficultyFromHash(t *testing.T) {
	// Hash with 8 leading zero bits
	hash1 := []byte{0x00, 0xFF, 0xFF}
	difficulty1 := GetDifficultyFromHash(hash1)
	if difficulty1 != 8 {
		t.Errorf("Expected difficulty 8, got %d", difficulty1)
	}

	// Hash with 16 leading zero bits
	hash2 := []byte{0x00, 0x00, 0xFF}
	difficulty2 := GetDifficultyFromHash(hash2)
	if difficulty2 != 16 {
		t.Errorf("Expected difficulty 16, got %d", difficulty2)
	}

	// Hash with no leading zeros
	hash3 := []byte{0xFF, 0xFF, 0xFF}
	difficulty3 := GetDifficultyFromHash(hash3)
	if difficulty3 != 0 {
		t.Errorf("Expected difficulty 0, got %d", difficulty3)
	}
}

func TestMeetsTargetDifficulty(t *testing.T) {
	// Hash with 8 leading zeros meets difficulty 8
	hash1 := []byte{0x00, 0xFF, 0xFF}
	if !MeetsTargetDifficulty(hash1, 8) {
		t.Error("Hash should meet difficulty 8")
	}

	// Hash with 8 leading zeros doesn't meet difficulty 16
	if MeetsTargetDifficulty(hash1, 16) {
		t.Error("Hash should not meet difficulty 16")
	}

	// Hash with 16 leading zeros meets difficulty 8
	hash2 := []byte{0x00, 0x00, 0xFF}
	if !MeetsTargetDifficulty(hash2, 8) {
		t.Error("Hash should meet lower difficulty")
	}
}

func TestHashToHex(t *testing.T) {
	hash := []byte{0x01, 0x23, 0xAB, 0xCD}
	hex := HashToHex(hash)

	expected := "0123abcd"
	if hex != expected {
		t.Errorf("Expected hex '%s', got '%s'", expected, hex)
	}
}

func TestHexToHash(t *testing.T) {
	hex := "0123abcd"
	hash, err := HexToHash(hex)
	if err != nil {
		t.Fatalf("HexToHash failed: %v", err)
	}

	expected := []byte{0x01, 0x23, 0xAB, 0xCD}
	if !bytes.Equal(hash, expected) {
		t.Errorf("Expected hash %v, got %v", expected, hash)
	}
}

func TestHexToHashInvalid(t *testing.T) {
	_, err := HexToHash("invalid")
	if err == nil {
		t.Error("Expected error for invalid hex string")
	}
}

func TestHashToHexRoundTrip(t *testing.T) {
	original := []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0}

	hex := HashToHex(original)
	recovered, err := HexToHash(hex)
	if err != nil {
		t.Fatalf("HexToHash failed: %v", err)
	}

	if !bytes.Equal(original, recovered) {
		t.Error("Round trip conversion failed")
	}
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
		if algo == "" {
			t.Error("Algorithm constant should not be empty")
		}
	}
}

func TestHashEmptyData(t *testing.T) {
	hasher, _ := NewHasher(AlgorithmSHA256)
	hash, err := hasher.Hash([]byte{})
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}

	if len(hash) == 0 {
		t.Error("Hash of empty data should still produce a hash")
	}
}

func TestHashMultipleEmptyData(t *testing.T) {
	hasher, _ := NewHasher(AlgorithmSHA256)
	hash, err := hasher.HashMultiple()
	if err != nil {
		t.Fatalf("HashMultiple failed: %v", err)
	}

	if len(hash) == 0 {
		t.Error("Hash should not be empty even with no data")
	}
}

func TestDifferentAlgorithmsDifferentHashes(t *testing.T) {
	data := []byte("test data")

	hasher1, _ := NewHasher(AlgorithmSHA256)
	hash1, _ := hasher1.Hash(data)

	hasher2, _ := NewHasher(AlgorithmSHA3_256)
	hash2, _ := hasher2.Hash(data)

	if bytes.Equal(hash1, hash2) {
		t.Error("Different algorithms should produce different hashes")
	}
}
