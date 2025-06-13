package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/zde37/forge/interfaces"
)

const (
	// TempFileExtension is the extension for temporary files
	TempFileExtension = ".tmp"

	// StateKeyPrefix is the prefix for state keys in storage
	StateKeyPrefix = "state:"

	// SnapshotKeyPrefix is the prefix for snapshot keys in storage
	SnapshotKeyPrefix = "snapshot:"
)

// FileStorage implements a file-based storage backend
// Uses one file per key with atomic writes
type FileStorage struct {
	mu       sync.RWMutex
	basePath string
	stats    interfaces.StorageStats
}

// NewFileStorage creates a new file-based storage
func NewFileStorage(basePath string) (*FileStorage, error) {
	// Create base directory if it doesn't exist
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	return &FileStorage{
		basePath: basePath,
	}, nil
}

// keyToFileName converts a key to a safe filename
func (s *FileStorage) keyToFileName(key []byte) string {
	// Use hash to ensure safe filename and avoid path traversal
	hash := sha256.Sum256(key)
	return hex.EncodeToString(hash[:])
}

// Put stores a key-value pair
func (s *FileStorage) Put(key []byte, value []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if key == nil {
		return fmt.Errorf("key cannot be nil")
	}

	fileName := s.keyToFileName(key)
	filePath := filepath.Join(s.basePath, fileName)

	// Check if this is a new key or an update
	isNewKey := true
	if info, err := os.Stat(filePath); err == nil {
		// Existing key - subtract old size
		s.stats.Size -= info.Size()
		isNewKey = false
	}

	// Write to temporary file first for atomic operation
	tmpPath := filePath + TempFileExtension
	if err := os.WriteFile(tmpPath, value, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tmpPath, filePath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to rename file: %w", err)
	}

	s.stats.Writes++
	s.stats.Size += int64(len(value))
	if isNewKey {
		s.stats.Keys++
	}

	return nil
}

// Get retrieves a value by key
func (s *FileStorage) Get(key []byte) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if key == nil {
		return nil, fmt.Errorf("key cannot be nil")
	}

	fileName := s.keyToFileName(key)
	filePath := filepath.Join(s.basePath, fileName)

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("key not found")
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	s.stats.Reads++
	return data, nil
}

// Delete removes a key-value pair
func (s *FileStorage) Delete(key []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if key == nil {
		return fmt.Errorf("key cannot be nil")
	}

	fileName := s.keyToFileName(key)
	filePath := filepath.Join(s.basePath, fileName)

	// Get file size before deletion for stats
	if info, err := os.Stat(filePath); err == nil {
		s.stats.Size -= info.Size()
		s.stats.Keys--
	}

	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	s.stats.Deletes++
	return nil
}

// Has checks if a key exists
func (s *FileStorage) Has(key []byte) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if key == nil {
		return false, fmt.Errorf("key cannot be nil")
	}

	fileName := s.keyToFileName(key)
	filePath := filepath.Join(s.basePath, fileName)

	_, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// BatchPut stores multiple key-value pairs
func (s *FileStorage) BatchPut(items map[string][]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for key, value := range items {
		fileName := s.keyToFileName([]byte(key))
		filePath := filepath.Join(s.basePath, fileName)

		// Check if this is a new key or an update
		isNewKey := true
		if info, err := os.Stat(filePath); err == nil {
			// Existing key - subtract old size
			s.stats.Size -= info.Size()
			isNewKey = false
		}

		// Write to temporary file
		tmpPath := filePath + TempFileExtension
		if err := os.WriteFile(tmpPath, value, 0644); err != nil {
			return fmt.Errorf("failed to write file for key %s: %w", key, err)
		}

		// Atomic rename
		if err := os.Rename(tmpPath, filePath); err != nil {
			os.Remove(tmpPath)
			return fmt.Errorf("failed to rename file for key %s: %w", key, err)
		}

		s.stats.Writes++
		s.stats.Size += int64(len(value))
		if isNewKey {
			s.stats.Keys++
		}
	}

	return nil
}

// BatchGet retrieves multiple values
func (s *FileStorage) BatchGet(keys [][]byte) (map[string][]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string][]byte, len(keys))

	for _, key := range keys {
		if key == nil {
			continue
		}

		fileName := s.keyToFileName(key)
		filePath := filepath.Join(s.basePath, fileName)

		data, err := os.ReadFile(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("failed to read file: %w", err)
		}

		result[string(key)] = data
		s.stats.Reads++
	}

	return result, nil
}

// BatchDelete removes multiple key-value pairs
func (s *FileStorage) BatchDelete(keys [][]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, key := range keys {
		if key == nil {
			continue
		}

		fileName := s.keyToFileName(key)
		filePath := filepath.Join(s.basePath, fileName)

		// Get file size before deletion
		if info, err := os.Stat(filePath); err == nil {
			s.stats.Size -= info.Size()
			s.stats.Keys--
		}

		if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to delete file: %w", err)
		}

		s.stats.Deletes++
	}

	return nil
}

// NewIterator creates an iterator with optional prefix filtering
func (s *FileStorage) NewIterator(prefix []byte) interfaces.Iterator {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// List all files in the directory
	entries, err := os.ReadDir(s.basePath)
	if err != nil {
		return &fileIterator{err: err}
	}

	// Collect file names (which are hashes)
	var fileNames []string
	for _, entry := range entries {
		if !entry.IsDir() && !bytes.HasSuffix([]byte(entry.Name()), []byte(TempFileExtension)) {
			fileNames = append(fileNames, entry.Name())
		}
	}

	// Sort for deterministic iteration
	sort.Strings(fileNames)

	return &fileIterator{
		basePath:  s.basePath,
		fileNames: fileNames,
		index:     -1,
	}
}

// BeginTransaction creates a new transaction
func (s *FileStorage) BeginTransaction() interfaces.Transaction {
	return &fileTransaction{
		storage: s,
		changes: make(map[string][]byte),
		deletes: make(map[string]bool),
	}
}

// Close closes the storage
func (s *FileStorage) Close() error {
	// Nothing to close for file storage
	return nil
}

// Compact compacts the storage (no-op for simple file storage)
func (s *FileStorage) Compact() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stats.Compactions++
	return nil
}

// GetStats returns storage statistics
func (s *FileStorage) GetStats() interfaces.StorageStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.stats
}

// fileIterator implements the Iterator interface for file storage
type fileIterator struct {
	basePath  string
	fileNames []string
	index     int
	err       error
}

// Next advances to the next entry
func (it *fileIterator) Next() bool {
	it.index++
	return it.index < len(it.fileNames)
}

// Key returns the current key (the file name hash)
func (it *fileIterator) Key() []byte {
	if it.index < 0 || it.index >= len(it.fileNames) {
		return nil
	}
	return []byte(it.fileNames[it.index])
}

// Value returns the current value
func (it *fileIterator) Value() []byte {
	if it.index < 0 || it.index >= len(it.fileNames) {
		return nil
	}

	filePath := filepath.Join(it.basePath, it.fileNames[it.index])
	data, err := os.ReadFile(filePath)
	if err != nil {
		it.err = err
		return nil
	}

	return data
}

// Error returns any iteration error
func (it *fileIterator) Error() error {
	return it.err
}

// Release releases iterator resources
func (it *fileIterator) Release() {
	it.fileNames = nil
}

// Seek positions the iterator at the first key >= target
func (it *fileIterator) Seek(key []byte) bool {
	targetStr := string(key)

	for i, k := range it.fileNames {
		if k >= targetStr {
			it.index = i - 1 // Will be incremented by Next()
			return true
		}
	}

	it.index = len(it.fileNames)
	return false
}

// fileTransaction implements the Transaction interface for file storage
type fileTransaction struct {
	storage   *FileStorage
	changes   map[string][]byte
	deletes   map[string]bool
	committed bool
}

// Put stages a put operation
func (tx *fileTransaction) Put(key []byte, value []byte) error {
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
	delete(tx.deletes, keyStr)

	return nil
}

// Get retrieves a value (from transaction changes or storage)
func (tx *fileTransaction) Get(key []byte) ([]byte, error) {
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
func (tx *fileTransaction) Delete(key []byte) error {
	if tx.committed {
		return fmt.Errorf("transaction already committed")
	}

	if key == nil {
		return fmt.Errorf("key cannot be nil")
	}

	keyStr := string(key)
	tx.deletes[keyStr] = true
	delete(tx.changes, keyStr)

	return nil
}

// Commit applies all changes
func (tx *fileTransaction) Commit() error {
	if tx.committed {
		return fmt.Errorf("transaction already committed")
	}

	tx.storage.mu.Lock()
	defer tx.storage.mu.Unlock()

	// Apply deletes
	for keyStr := range tx.deletes {
		fileName := tx.storage.keyToFileName([]byte(keyStr))
		filePath := filepath.Join(tx.storage.basePath, fileName)

		if info, err := os.Stat(filePath); err == nil {
			tx.storage.stats.Size -= info.Size()
			tx.storage.stats.Keys--
		}

		if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to delete file: %w", err)
		}

		tx.storage.stats.Deletes++
	}

	// Apply puts
	for keyStr, value := range tx.changes {
		fileName := tx.storage.keyToFileName([]byte(keyStr))
		filePath := filepath.Join(tx.storage.basePath, fileName)

		// Check if this is a new key or an update
		isNewKey := true
		if info, err := os.Stat(filePath); err == nil {
			// Existing key - subtract old size
			tx.storage.stats.Size -= info.Size()
			isNewKey = false
		}

		tmpPath := filePath + TempFileExtension
		if err := os.WriteFile(tmpPath, value, 0644); err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}

		if err := os.Rename(tmpPath, filePath); err != nil {
			os.Remove(tmpPath)
			return fmt.Errorf("failed to rename file: %w", err)
		}

		tx.storage.stats.Writes++
		tx.storage.stats.Size += int64(len(value))
		if isNewKey {
			tx.storage.stats.Keys++
		}
	}

	tx.committed = true
	return nil
}

// Rollback discards all changes
func (tx *fileTransaction) Rollback() error {
	if tx.committed {
		return fmt.Errorf("transaction already committed")
	}

	tx.changes = make(map[string][]byte)
	tx.deletes = make(map[string]bool)
	tx.committed = true

	return nil
}

// Discard discards the transaction
func (tx *fileTransaction) Discard() {
	tx.changes = nil
	tx.deletes = nil
	tx.committed = true
}
