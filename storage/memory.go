package storage

import (
	"bytes"
	"fmt"
	"sort"
	"sync"

	"github.com/zde37/forge/interfaces"
)

// MemoryStorage implements an in-memory storage backend
type MemoryStorage struct {
	mu    sync.RWMutex
	data  map[string][]byte
	stats interfaces.StorageStats
}

// NewMemoryStorage creates a new in-memory storage
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string][]byte),
	}
}

// Put stores a key-value pair
func (s *MemoryStorage) Put(key []byte, value []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if key == nil {
		return fmt.Errorf("key cannot be nil")
	}

	keyStr := string(key)

	// Track if this is a new key
	if _, exists := s.data[keyStr]; !exists {
		s.stats.Keys++
	}

	// Copy value to prevent external modification
	valueCopy := make([]byte, len(value))
	copy(valueCopy, value)

	s.data[keyStr] = valueCopy
	s.stats.Writes++
	s.stats.Size += int64(len(value))

	return nil
}

// Get retrieves a value by key
func (s *MemoryStorage) Get(key []byte) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if key == nil {
		return nil, fmt.Errorf("key cannot be nil")
	}

	value, exists := s.data[string(key)]
	if !exists {
		return nil, fmt.Errorf("key not found")
	}

	s.stats.Reads++

	// Return a copy to prevent external modification
	result := make([]byte, len(value))
	copy(result, value)
	return result, nil
}

// Delete removes a key-value pair
func (s *MemoryStorage) Delete(key []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if key == nil {
		return fmt.Errorf("key cannot be nil")
	}

	keyStr := string(key)
	if value, exists := s.data[keyStr]; exists {
		s.stats.Size -= int64(len(value))
		s.stats.Keys--
		delete(s.data, keyStr)
		s.stats.Deletes++
	}

	return nil
}

// Has checks if a key exists
func (s *MemoryStorage) Has(key []byte) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if key == nil {
		return false, fmt.Errorf("key cannot be nil")
	}

	_, exists := s.data[string(key)]
	return exists, nil
}

// BatchPut stores multiple key-value pairs
func (s *MemoryStorage) BatchPut(items map[string][]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for key, value := range items {
		// Track if this is a new key
		if _, exists := s.data[key]; !exists {
			s.stats.Keys++
		}

		// Copy value
		valueCopy := make([]byte, len(value))
		copy(valueCopy, value)

		s.data[key] = valueCopy
		s.stats.Writes++
		s.stats.Size += int64(len(value))
	}

	return nil
}

// BatchGet retrieves multiple values
func (s *MemoryStorage) BatchGet(keys [][]byte) (map[string][]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string][]byte, len(keys))

	for _, key := range keys {
		if key == nil {
			continue
		}

		keyStr := string(key)
		if value, exists := s.data[keyStr]; exists {
			// Copy value
			valueCopy := make([]byte, len(value))
			copy(valueCopy, value)
			result[keyStr] = valueCopy
			s.stats.Reads++
		}
	}

	return result, nil
}

// BatchDelete removes multiple key-value pairs
func (s *MemoryStorage) BatchDelete(keys [][]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, key := range keys {
		if key == nil {
			continue
		}

		keyStr := string(key)
		if value, exists := s.data[keyStr]; exists {
			s.stats.Size -= int64(len(value))
			s.stats.Keys--
			delete(s.data, keyStr)
			s.stats.Deletes++
		}
	}

	return nil
}

// NewIterator creates an iterator with optional prefix filtering
func (s *MemoryStorage) NewIterator(prefix []byte) interfaces.Iterator {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Collect matching keys
	var keys []string

	for key := range s.data {
		if prefix == nil || bytes.HasPrefix([]byte(key), prefix) {
			keys = append(keys, key)
		}
	}

	// Sort keys for deterministic iteration
	sort.Strings(keys)

	// Copy data for the iterator
	data := make(map[string][]byte, len(keys))
	for _, key := range keys {
		valueCopy := make([]byte, len(s.data[key]))
		copy(valueCopy, s.data[key])
		data[key] = valueCopy
	}

	return &memoryIterator{
		keys:  keys,
		data:  data,
		index: -1,
	}
}

// BeginTransaction creates a new transaction
func (s *MemoryStorage) BeginTransaction() interfaces.Transaction {
	return &memoryTransaction{
		storage: s,
		changes: make(map[string][]byte),
		deletes: make(map[string]bool),
	}
}

// Close closes the storage (no-op for memory storage)
func (s *MemoryStorage) Close() error {
	return nil
}

// Compact compacts the storage (no-op for memory storage)
func (s *MemoryStorage) Compact() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stats.Compactions++
	return nil
}

// GetStats returns storage statistics
func (s *MemoryStorage) GetStats() interfaces.StorageStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.stats
}

// memoryIterator implements the Iterator interface
type memoryIterator struct {
	keys  []string
	data  map[string][]byte
	index int
	err   error
}

// Next advances to the next entry
func (it *memoryIterator) Next() bool {
	it.index++
	return it.index < len(it.keys)
}

// Key returns the current key
func (it *memoryIterator) Key() []byte {
	if it.index < 0 || it.index >= len(it.keys) {
		return nil
	}
	return []byte(it.keys[it.index])
}

// Value returns the current value
func (it *memoryIterator) Value() []byte {
	if it.index < 0 || it.index >= len(it.keys) {
		return nil
	}
	return it.data[it.keys[it.index]]
}

// Error returns any iteration error
func (it *memoryIterator) Error() error {
	return it.err
}

// Release releases iterator resources
func (it *memoryIterator) Release() {
	it.keys = nil
	it.data = nil
}

// Seek positions the iterator at the first key >= target
func (it *memoryIterator) Seek(key []byte) bool {
	targetStr := string(key)

	for i, k := range it.keys {
		if k >= targetStr {
			it.index = i - 1 // Will be incremented by Next()
			return true
		}
	}

	it.index = len(it.keys)
	return false
}

// memoryTransaction implements the Transaction interface
type memoryTransaction struct {
	storage   *MemoryStorage
	changes   map[string][]byte
	deletes   map[string]bool
	committed bool
}

// Put stages a put operation
func (tx *memoryTransaction) Put(key []byte, value []byte) error {
	if tx.committed {
		return fmt.Errorf("transaction already committed")
	}

	if key == nil {
		return fmt.Errorf("key cannot be nil")
	}

	keyStr := string(key)
	valueCopy := make([]byte, len(value))
	copy(valueCopy, value)

	tx.changes[keyStr] = valueCopy
	delete(tx.deletes, keyStr) // Cancel any pending delete

	return nil
}

// Get retrieves a value (from transaction changes or storage)
func (tx *memoryTransaction) Get(key []byte) ([]byte, error) {
	if key == nil {
		return nil, fmt.Errorf("key cannot be nil")
	}

	keyStr := string(key)

	// Check if deleted in this transaction
	if tx.deletes[keyStr] {
		return nil, fmt.Errorf("key not found")
	}

	// Check transaction changes first
	if value, exists := tx.changes[keyStr]; exists {
		result := make([]byte, len(value))
		copy(result, value)
		return result, nil
	}

	// Fall back to storage
	return tx.storage.Get(key)
}

// Delete stages a delete operation
func (tx *memoryTransaction) Delete(key []byte) error {
	if tx.committed {
		return fmt.Errorf("transaction already committed")
	}

	if key == nil {
		return fmt.Errorf("key cannot be nil")
	}

	keyStr := string(key)
	tx.deletes[keyStr] = true
	delete(tx.changes, keyStr) // Cancel any pending put

	return nil
}

// Commit applies all changes
func (tx *memoryTransaction) Commit() error {
	if tx.committed {
		return fmt.Errorf("transaction already committed")
	}

	tx.storage.mu.Lock()
	defer tx.storage.mu.Unlock()

	// Apply deletes
	for key := range tx.deletes {
		if value, exists := tx.storage.data[key]; exists {
			tx.storage.stats.Size -= int64(len(value))
			tx.storage.stats.Keys--
			delete(tx.storage.data, key)
			tx.storage.stats.Deletes++
		}
	}

	// Apply puts
	for key, value := range tx.changes {
		if _, exists := tx.storage.data[key]; !exists {
			tx.storage.stats.Keys++
		}
		tx.storage.data[key] = value
		tx.storage.stats.Writes++
		tx.storage.stats.Size += int64(len(value))
	}

	tx.committed = true
	return nil
}

// Rollback discards all changes
func (tx *memoryTransaction) Rollback() error {
	if tx.committed {
		return fmt.Errorf("transaction already committed")
	}

	tx.changes = make(map[string][]byte)
	tx.deletes = make(map[string]bool)
	tx.committed = true

	return nil
}

// Discard discards the transaction
func (tx *memoryTransaction) Discard() {
	tx.changes = nil
	tx.deletes = nil
	tx.committed = true
}
