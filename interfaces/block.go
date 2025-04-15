package interfaces

import (
	"time"
)

// Block defines the interface for a block in any consensus mechanism.
// This abstraction allows different block implementations while maintaining
// a consistent interface for consensus operations.
type Block interface {
	// GetIndex returns the block's position in the chain
	GetIndex() uint64

	// GetTimestamp returns when the block was created
	GetTimestamp() time.Time

	// GetPreviousHash returns the hash of the previous block
	GetPreviousHash() string

	// GetHash returns this block's hash
	GetHash() string

	// SetHash sets the block's hash (used after mining/consensus)
	SetHash(hash string)

	// GetData returns the block's payload data
	GetData() []byte

	// SetData sets the block's payload data
	SetData(data []byte)

	// GetNonce returns the nonce (for PoW consensus)
	GetNonce() uint64

	// SetNonce sets the nonce value
	SetNonce(nonce uint64)

	// GetDifficulty returns the block's difficulty/target
	GetDifficulty() any

	// SetDifficulty sets the block's difficulty
	SetDifficulty(difficulty any)

	// GetProof returns the consensus proof (PoW hash, PoS signature, etc.)
	GetProof() []byte

	// SetProof sets the consensus proof
	SetProof(proof []byte)

	// GetProposer returns the identity of who proposed this block
	GetProposer() string

	// SetProposer sets who proposed this block
	SetProposer(proposer string)

	// Validate performs basic validation on the block structure
	Validate() error

	// Clone creates a deep copy of the block
	Clone() Block

	// Serialize converts the block to bytes for storage/transmission
	Serialize() ([]byte, error)

	// GetSize returns the size of the block in bytes
	GetSize() int

	// GetMetadata returns additional block metadata
	GetMetadata() map[string]any

	// SetMetadata sets additional block metadata
	SetMetadata(metadata map[string]any)
}