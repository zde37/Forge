package blockchain

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/zde37/forge/hash"
	"github.com/zde37/forge/interfaces"
	"maps"
)

// Block represents a Proof of Work block
type Block struct {
	Index        uint64
	Timestamp    time.Time
	Data         []byte
	PreviousHash []byte
	Hash         []byte
	Nonce        uint64
	Difficulty   uint64
	Proposer     string
	Proof        []byte
	Metadata     map[string]any
	hasher       interfaces.Hasher
}

// NewBlock creates a new PoW block
func NewBlock(index uint64, data []byte, previousHash []byte, difficulty uint64) *Block {
	hasher, _ := hash.NewHasher(hash.AlgorithmSHA256)
	return &Block{
		Index:        index,
		Timestamp:    time.Now(),
		Data:         data,
		PreviousHash: previousHash,
		Difficulty:   difficulty,
		hasher:       hasher,
		Metadata:     make(map[string]any),
	}
}

// GetIndex returns the block index/height
func (b *Block) GetIndex() uint64 {
	return b.Index
}

// GetTimestamp returns when the block was created
func (b *Block) GetTimestamp() time.Time {
	return b.Timestamp
}

// GetPreviousHash returns the previous block's hash as hex string
func (b *Block) GetPreviousHash() string {
	return hex.EncodeToString(b.PreviousHash)
}

// GetHashString is a helper method to get hash as hex string (not from interface)
func (b *Block) GetHashString() string {
	hash, _ := b.ComputeHash()
	return hex.EncodeToString(hash)
}

// SetHashBytes sets the block's hash directly from bytes (not from interface)
// This is useful when loading blocks from storage
func (b *Block) SetHashFromBytes(hash []byte) {
	b.Hash = hash
}

// GetData returns the block's data
func (b *Block) GetData() []byte {
	return b.Data
}

// SetData sets the block's data
func (b *Block) SetData(data []byte) {
	b.Data = data
	// Invalidate cached hash since data changed
	b.InvalidateCache()
}

// GetTransactions returns the transactions in the block
func (b *Block) GetTransactions() [][]byte {
	if len(b.Data) == 0 {
		return [][]byte{}
	}

	// Data contains serialized transactions separated by a delimiter
	// Each transaction is separated by a newline character
	transactions := bytes.Split(b.Data, []byte("\n"))

	// Filter out empty transactions
	var result [][]byte
	for _, tx := range transactions {
		if len(tx) > 0 {
			result = append(result, tx)
		}
	}
	return result
}

// GetNonce returns the current nonce value
func (b *Block) GetNonce() uint64 {
	return b.Nonce
}

// SetNonce sets the nonce value
func (b *Block) SetNonce(nonce uint64) {
	b.Nonce = nonce
	// Invalidate cached hash since nonce changed
	b.InvalidateCache()
}

// GetDifficulty returns the mining difficulty as any
func (b *Block) GetDifficulty() any {
	return b.Difficulty
}

// SetDifficulty sets the mining difficulty from any
func (b *Block) SetDifficulty(difficulty any) {
	if d, ok := difficulty.(uint64); ok {
		b.Difficulty = d
	}
}

// GetDifficultyUint64 returns the mining difficulty as uint64
func (b *Block) GetDifficultyUint64() uint64 {
	return b.Difficulty
}

// GetProof returns the consensus proof (the hash for PoW)
func (b *Block) GetProof() []byte {
	if b.Proof == nil {
		return b.Hash
	}
	return b.Proof
}

// SetProof sets the consensus proof
func (b *Block) SetProof(proof []byte) {
	b.Proof = proof
}

// GetProposer returns who proposed this block
func (b *Block) GetProposer() string {
	return b.Proposer
}

// SetProposer sets who proposed this block
func (b *Block) SetProposer(proposer string) {
	b.Proposer = proposer
}

// Validate performs basic validation
func (b *Block) Validate() error {
	if len(b.Hash) == 0 {
		return fmt.Errorf("block hash is empty")
	}
	if b.Timestamp.IsZero() {
		return fmt.Errorf("block timestamp is invalid")
	}
	return nil
}

// Clone creates a copy of the block
func (b *Block) Clone() interfaces.Block {
	clone := &Block{
		Index:      b.Index,
		Timestamp:  b.Timestamp,
		Data:       make([]byte, len(b.Data)),
		Hash:       make([]byte, len(b.Hash)),
		Nonce:      b.Nonce,
		Difficulty: b.Difficulty,
		Proposer:   b.Proposer,
		hasher:     b.hasher,
		Metadata:   make(map[string]any),
	}

	if b.PreviousHash != nil {
		clone.PreviousHash = make([]byte, len(b.PreviousHash))
		copy(clone.PreviousHash, b.PreviousHash)
	}

	if b.Proof != nil {
		clone.Proof = make([]byte, len(b.Proof))
		copy(clone.Proof, b.Proof)
	}

	copy(clone.Data, b.Data)
	copy(clone.Hash, b.Hash)

	maps.Copy(clone.Metadata, b.Metadata)

	return clone
}

// Serialize converts the block to bytes
func (b *Block) Serialize() ([]byte, error) {
	var buf bytes.Buffer

	// Write index
	binary.Write(&buf, binary.BigEndian, b.Index)

	// Write timestamp
	binary.Write(&buf, binary.BigEndian, b.Timestamp.Unix())

	// Write data length and data
	binary.Write(&buf, binary.BigEndian, uint32(len(b.Data)))
	buf.Write(b.Data)

	// Write previous hash
	buf.Write(b.PreviousHash)

	// Write hash
	buf.Write(b.Hash)

	// Write nonce
	binary.Write(&buf, binary.BigEndian, b.Nonce)

	// Write difficulty
	binary.Write(&buf, binary.BigEndian, b.Difficulty)

	return buf.Bytes(), nil
}

// GetSize returns the size of the block in bytes
func (b *Block) GetSize() int {
	serialized, _ := b.Serialize()
	return len(serialized)
}

// GetMetadata returns additional block metadata
func (b *Block) GetMetadata() map[string]any {
	if b.Metadata == nil {
		b.Metadata = make(map[string]any)
	}
	return b.Metadata
}

// SetMetadata sets additional block metadata
func (b *Block) SetMetadata(metadata map[string]any) {
	b.Metadata = metadata
}

// CalculateHash computes the block's hash based on its contents
func (b *Block) CalculateHash() ([]byte, error) {
	// Serialize block data for hashing
	record := b.serializeForHash()
	return b.hasher.Hash(record)
}

// serializeForHash creates a byte representation of the block for hashing
func (b *Block) serializeForHash() []byte {
	var buf bytes.Buffer

	// Write index
	binary.Write(&buf, binary.BigEndian, b.Index)

	// Write timestamp
	binary.Write(&buf, binary.BigEndian, b.Timestamp.Unix())

	// Write data
	buf.Write(b.Data)

	// Write previous hash
	buf.Write(b.PreviousHash)

	// Write nonce
	binary.Write(&buf, binary.BigEndian, b.Nonce)

	// Write difficulty
	binary.Write(&buf, binary.BigEndian, b.Difficulty)

	return buf.Bytes()
}

// SetHashBytes sets the hash directly from bytes
func (b *Block) SetHashBytes(hash []byte) {
	b.Hash = hash
}


// Hashable interface implementation

// GetHashableBytes returns the byte representation for hashing
func (b *Block) GetHashableBytes() ([]byte, error) {
	return b.serializeForHash(), nil
}

// GetHashAlgorithm returns the preferred hash algorithm for this block
func (b *Block) GetHashAlgorithm() string {
	if b.hasher != nil {
		return b.hasher.GetAlgorithm()
	}
	return string(hash.AlgorithmSHA256) // default
}

// ComputeHash calculates and returns the hash of the block
func (b *Block) ComputeHash() ([]byte, error) {
	// Use cached hash if available
	if len(b.Hash) > 0 {
		return b.Hash, nil
	}

	// Calculate new hash
	hash, err := b.CalculateHash()
	if err != nil {
		return nil, err
	}

	// Cache it
	b.Hash = hash
	return hash, nil
}

// GetCachedHash returns the cached hash if available
func (b *Block) GetCachedHash() []byte {
	return b.Hash
}

// InvalidateCache clears the cached hash value
func (b *Block) InvalidateCache() {
	b.Hash = nil
}

// Verify checks if a given hash matches this block's hash
func (b *Block) Verify(hash []byte) (bool, error) {
	blockHash, err := b.ComputeHash()
	if err != nil {
		return false, err
	}
	return bytes.Equal(blockHash, hash), nil
}

// GetHashBytes returns the hash as bytes
func (b *Block) GetHashBytes() []byte {
	return b.Hash
}

// GetPreviousHashBytes returns the previous hash as bytes
func (b *Block) GetPreviousHashBytes() []byte {
	return b.PreviousHash
}

// IsValid checks if the block meets the PoW requirements
func (b *Block) IsValid() bool {
	// Check if hash meets difficulty target
	hashInt := hash.GetDifficultyFromHash(b.Hash)
	target := hash.CalculateTarget(b.Difficulty, 32) // SHA256 has 32 byte output
	targetInt := hash.GetDifficultyFromHash(target)

	return hashInt >= targetInt
}