package storage

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestNewFileStorage(t *testing.T) {
	tmpDir := t.TempDir()

	storage, err := NewFileStorage(tmpDir)

	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	if storage == nil {
		t.Fatal("NewFileStorage returned nil")
	}

	if storage.basePath != tmpDir {
		t.Errorf("Expected base path '%s', got '%s'", tmpDir, storage.basePath)
	}
}

func TestNewFileStorageCreatesDirectory(t *testing.T) {
	tmpDir := filepath.Join(t.TempDir(), "new", "nested", "dir")

	storage, err := NewFileStorage(tmpDir)

	if err != nil {
		t.Fatalf("NewFileStorage failed: %v", err)
	}

	if storage == nil {
		t.Fatal("NewFileStorage returned nil")
	}

	// Verify directory was created
	info, err := os.Stat(tmpDir)
	if err != nil {
		t.Errorf("Directory was not created: %v", err)
	}

	if !info.IsDir() {
		t.Error("Path is not a directory")
	}
}

func TestFileStoragePut(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	key := []byte("test-key")
	value := []byte("test-value")

	err := storage.Put(key, value)

	if err != nil {
		t.Errorf("Put failed: %v", err)
	}

	// Verify stats updated
	stats := storage.GetStats()
	if stats.Writes != 1 {
		t.Errorf("Expected 1 write, got %d", stats.Writes)
	}

	if stats.Keys != 1 {
		t.Errorf("Expected 1 key, got %d", stats.Keys)
	}
}

func TestFileStoragePutNilKey(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	err := storage.Put(nil, []byte("value"))

	if err == nil {
		t.Error("Expected error when putting nil key")
	}
}

func TestFileStorageGet(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	key := []byte("test-key")
	value := []byte("test-value")

	storage.Put(key, value)

	retrievedValue, err := storage.Get(key)

	if err != nil {
		t.Errorf("Get failed: %v", err)
	}

	if !bytes.Equal(retrievedValue, value) {
		t.Errorf("Expected value '%s', got '%s'", value, retrievedValue)
	}

	// Verify stats updated
	stats := storage.GetStats()
	if stats.Reads != 1 {
		t.Errorf("Expected 1 read, got %d", stats.Reads)
	}
}

func TestFileStorageGetNilKey(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	_, err := storage.Get(nil)

	if err == nil {
		t.Error("Expected error when getting nil key")
	}
}

func TestFileStorageGetNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	_, err := storage.Get([]byte("non-existent"))

	if err == nil {
		t.Error("Expected error when getting non-existent key")
	}
}

func TestFileStorageDelete(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	key := []byte("test-key")
	value := []byte("test-value")

	storage.Put(key, value)

	err := storage.Delete(key)

	if err != nil {
		t.Errorf("Delete failed: %v", err)
	}

	// Verify key no longer exists
	_, err = storage.Get(key)
	if err == nil {
		t.Error("Key should not exist after delete")
	}

	// Verify stats updated
	stats := storage.GetStats()
	if stats.Deletes != 1 {
		t.Errorf("Expected 1 delete, got %d", stats.Deletes)
	}

	if stats.Keys != 0 {
		t.Errorf("Expected 0 keys, got %d", stats.Keys)
	}
}

func TestFileStorageDeleteNilKey(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	err := storage.Delete(nil)

	if err == nil {
		t.Error("Expected error when deleting nil key")
	}
}

func TestFileStorageDeleteNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	err := storage.Delete([]byte("non-existent"))

	// Should not error when deleting non-existent key
	if err != nil {
		t.Errorf("Delete of non-existent key should not error: %v", err)
	}
}

func TestFileStorageHas(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	key := []byte("test-key")
	value := []byte("test-value")

	exists, err := storage.Has(key)
	if err != nil {
		t.Errorf("Has failed: %v", err)
	}

	if exists {
		t.Error("Key should not exist initially")
	}

	storage.Put(key, value)

	exists, err = storage.Has(key)
	if err != nil {
		t.Errorf("Has failed: %v", err)
	}

	if !exists {
		t.Error("Key should exist after Put")
	}
}

func TestFileStorageHasNilKey(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	_, err := storage.Has(nil)

	if err == nil {
		t.Error("Expected error when checking nil key")
	}
}

func TestFileStorageBatchPut(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	items := map[string][]byte{
		"key1": []byte("value1"),
		"key2": []byte("value2"),
		"key3": []byte("value3"),
	}

	err := storage.BatchPut(items)

	if err != nil {
		t.Errorf("BatchPut failed: %v", err)
	}

	// Verify all items were stored
	for key, expectedValue := range items {
		value, err := storage.Get([]byte(key))
		if err != nil {
			t.Errorf("Failed to get key '%s': %v", key, err)
		}

		if !bytes.Equal(value, expectedValue) {
			t.Errorf("Key '%s': expected value '%s', got '%s'", key, expectedValue, value)
		}
	}

	// Verify stats
	stats := storage.GetStats()
	if stats.Writes != 3 {
		t.Errorf("Expected 3 writes, got %d", stats.Writes)
	}

	if stats.Keys != 3 {
		t.Errorf("Expected 3 keys, got %d", stats.Keys)
	}
}

func TestFileStorageBatchGet(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	// Put some data
	storage.Put([]byte("key1"), []byte("value1"))
	storage.Put([]byte("key2"), []byte("value2"))
	storage.Put([]byte("key3"), []byte("value3"))

	keys := [][]byte{
		[]byte("key1"),
		[]byte("key2"),
		[]byte("key3"),
	}

	results, err := storage.BatchGet(keys)

	if err != nil {
		t.Errorf("BatchGet failed: %v", err)
	}

	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	if !bytes.Equal(results["key1"], []byte("value1")) {
		t.Error("key1 value incorrect")
	}

	if !bytes.Equal(results["key2"], []byte("value2")) {
		t.Error("key2 value incorrect")
	}

	if !bytes.Equal(results["key3"], []byte("value3")) {
		t.Error("key3 value incorrect")
	}
}

func TestFileStorageBatchGetWithNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	storage.Put([]byte("key1"), []byte("value1"))

	keys := [][]byte{
		[]byte("key1"),
		[]byte("non-existent"),
	}

	results, err := storage.BatchGet(keys)

	if err != nil {
		t.Errorf("BatchGet failed: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}

	if !bytes.Equal(results["key1"], []byte("value1")) {
		t.Error("key1 value incorrect")
	}

	if _, exists := results["non-existent"]; exists {
		t.Error("Non-existent key should not be in results")
	}
}

func TestFileStorageBatchDelete(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	// Put some data
	storage.Put([]byte("key1"), []byte("value1"))
	storage.Put([]byte("key2"), []byte("value2"))
	storage.Put([]byte("key3"), []byte("value3"))

	keys := [][]byte{
		[]byte("key1"),
		[]byte("key2"),
	}

	err := storage.BatchDelete(keys)

	if err != nil {
		t.Errorf("BatchDelete failed: %v", err)
	}

	// Verify keys were deleted
	_, err = storage.Get([]byte("key1"))
	if err == nil {
		t.Error("key1 should be deleted")
	}

	_, err = storage.Get([]byte("key2"))
	if err == nil {
		t.Error("key2 should be deleted")
	}

	// Verify key3 still exists
	value, err := storage.Get([]byte("key3"))
	if err != nil {
		t.Error("key3 should still exist")
	}

	if !bytes.Equal(value, []byte("value3")) {
		t.Error("key3 value incorrect")
	}
}

func TestFileStorageNewIterator(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	// Put some data
	storage.Put([]byte("key1"), []byte("value1"))
	storage.Put([]byte("key2"), []byte("value2"))
	storage.Put([]byte("key3"), []byte("value3"))

	iter := storage.NewIterator(nil)

	if iter == nil {
		t.Fatal("NewIterator returned nil")
	}

	defer iter.Release()

	count := 0
	for iter.Next() {
		count++

		key := iter.Key()
		value := iter.Value()

		if key == nil {
			t.Error("Iterator key should not be nil")
		}

		if value == nil {
			t.Error("Iterator value should not be nil")
		}
	}

	if count != 3 {
		t.Errorf("Expected to iterate over 3 items, got %d", count)
	}

	if iter.Error() != nil {
		t.Errorf("Iterator error: %v", iter.Error())
	}
}

func TestFileStorageIteratorSeek(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	// Put some data
	storage.Put([]byte("key1"), []byte("value1"))
	storage.Put([]byte("key2"), []byte("value2"))
	storage.Put([]byte("key3"), []byte("value3"))

	iter := storage.NewIterator(nil)
	defer iter.Release()

	// Note: Seek operates on hashed filenames, not original keys
	// This test verifies Seek doesn't panic and returns appropriate result
	result := iter.Seek([]byte("some-key"))

	// Result will depend on hash comparisons
	_ = result // Just verify no panic
}

func TestFileStorageBeginTransaction(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	tx := storage.BeginTransaction()

	if tx == nil {
		t.Fatal("BeginTransaction returned nil")
	}
}

func TestFileStorageTransactionPut(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	tx := storage.BeginTransaction()

	err := tx.Put([]byte("key1"), []byte("value1"))
	if err != nil {
		t.Errorf("Transaction Put failed: %v", err)
	}

	// Value should not be in storage yet
	_, err = storage.Get([]byte("key1"))
	if err == nil {
		t.Error("Value should not be in storage before commit")
	}

	err = tx.Commit()
	if err != nil {
		t.Errorf("Transaction Commit failed: %v", err)
	}

	// Value should now be in storage
	value, err := storage.Get([]byte("key1"))
	if err != nil {
		t.Errorf("Get failed after commit: %v", err)
	}

	if !bytes.Equal(value, []byte("value1")) {
		t.Error("Value incorrect after commit")
	}
}

func TestFileStorageTransactionGet(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	storage.Put([]byte("existing-key"), []byte("existing-value"))

	tx := storage.BeginTransaction()

	// Get existing key
	value, err := tx.Get([]byte("existing-key"))
	if err != nil {
		t.Errorf("Transaction Get failed: %v", err)
	}

	if !bytes.Equal(value, []byte("existing-value")) {
		t.Error("Transaction Get returned wrong value")
	}

	// Put new key in transaction
	tx.Put([]byte("new-key"), []byte("new-value"))

	// Get new key from transaction
	value, err = tx.Get([]byte("new-key"))
	if err != nil {
		t.Errorf("Transaction Get of new key failed: %v", err)
	}

	if !bytes.Equal(value, []byte("new-value")) {
		t.Error("Transaction Get of new key returned wrong value")
	}
}

func TestFileStorageTransactionDelete(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	storage.Put([]byte("key1"), []byte("value1"))

	tx := storage.BeginTransaction()

	err := tx.Delete([]byte("key1"))
	if err != nil {
		t.Errorf("Transaction Delete failed: %v", err)
	}

	// Key should still exist in storage before commit
	_, err = storage.Get([]byte("key1"))
	if err != nil {
		t.Error("Key should still exist in storage before commit")
	}

	err = tx.Commit()
	if err != nil {
		t.Errorf("Transaction Commit failed: %v", err)
	}

	// Key should be deleted after commit
	_, err = storage.Get([]byte("key1"))
	if err == nil {
		t.Error("Key should be deleted after commit")
	}
}

func TestFileStorageTransactionRollback(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	tx := storage.BeginTransaction()

	tx.Put([]byte("key1"), []byte("value1"))
	tx.Put([]byte("key2"), []byte("value2"))

	err := tx.Rollback()
	if err != nil {
		t.Errorf("Transaction Rollback failed: %v", err)
	}

	// Values should not be in storage
	_, err = storage.Get([]byte("key1"))
	if err == nil {
		t.Error("key1 should not exist after rollback")
	}

	_, err = storage.Get([]byte("key2"))
	if err == nil {
		t.Error("key2 should not exist after rollback")
	}
}

func TestFileStorageTransactionCommitTwice(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	tx := storage.BeginTransaction()

	tx.Put([]byte("key1"), []byte("value1"))
	tx.Commit()

	err := tx.Commit()

	if err == nil {
		t.Error("Expected error when committing transaction twice")
	}
}

func TestFileStorageTransactionPutAfterCommit(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	tx := storage.BeginTransaction()

	tx.Put([]byte("key1"), []byte("value1"))
	tx.Commit()

	err := tx.Put([]byte("key2"), []byte("value2"))

	if err == nil {
		t.Error("Expected error when putting after commit")
	}
}

func TestFileStorageClose(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	err := storage.Close()

	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

func TestFileStorageCompact(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	err := storage.Compact()

	if err != nil {
		t.Errorf("Compact failed: %v", err)
	}

	stats := storage.GetStats()
	if stats.Compactions != 1 {
		t.Errorf("Expected 1 compaction, got %d", stats.Compactions)
	}
}

func TestFileStorageGetStats(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	storage.Put([]byte("key1"), []byte("value1"))
	storage.Put([]byte("key2"), []byte("value2"))
	storage.Get([]byte("key1"))
	storage.Delete([]byte("key1"))

	stats := storage.GetStats()

	if stats.Writes != 2 {
		t.Errorf("Expected 2 writes, got %d", stats.Writes)
	}

	if stats.Reads != 1 {
		t.Errorf("Expected 1 read, got %d", stats.Reads)
	}

	if stats.Deletes != 1 {
		t.Errorf("Expected 1 delete, got %d", stats.Deletes)
	}

	if stats.Keys != 1 {
		t.Errorf("Expected 1 key remaining, got %d", stats.Keys)
	}
}

func TestFileStorageConcurrentAccess(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	var wg sync.WaitGroup
	iterations := 50

	// Concurrent writes
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			key := fmt.Appendf(nil, "key-%d", index)
			value := fmt.Appendf(nil, "value-%d", index)
			storage.Put(key, value)
		}(i)
	}

	// Concurrent reads
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			key := []byte(fmt.Sprintf("key-%d", index))
			storage.Get(key)
		}(i)
	}

	wg.Wait()

	// Should not panic or deadlock
}

func TestFileStorageKeyToFileName(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	key1 := []byte("test-key")
	key2 := []byte("test-key")
	key3 := []byte("different-key")

	fileName1 := storage.keyToFileName(key1)
	fileName2 := storage.keyToFileName(key2)
	fileName3 := storage.keyToFileName(key3)

	// Same key should produce same filename
	if fileName1 != fileName2 {
		t.Error("Same key should produce same filename")
	}

	// Different key should produce different filename
	if fileName1 == fileName3 {
		t.Error("Different keys should produce different filenames")
	}

	// Filename should be a hex string (hash)
	if len(fileName1) != 64 { // SHA256 hex string length
		t.Errorf("Expected filename length 64, got %d", len(fileName1))
	}
}

func TestFileStorageAtomicWrite(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	key := []byte("test-key")
	value := []byte("test-value")

	err := storage.Put(key, value)
	if err != nil {
		t.Errorf("Put failed: %v", err)
	}

	// Verify no temp files left behind
	entries, _ := os.ReadDir(tmpDir)
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == TempFileExtension {
			t.Errorf("Temp file left behind: %s", entry.Name())
		}
	}
}

func TestFileStorageIteratorRelease(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	storage.Put([]byte("key1"), []byte("value1"))

	iter := storage.NewIterator(nil)

	iter.Release()

	// After release, internal state should be cleared
	fileIter := iter.(*fileIterator)
	if fileIter.fileNames != nil {
		t.Error("File names should be nil after release")
	}
}

func TestFileStorageTransactionDiscard(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	tx := storage.BeginTransaction()

	tx.Put([]byte("key1"), []byte("value1"))

	tx.Discard()

	// Transaction should be marked as committed (discarded)
	fileTx := tx.(*fileTransaction)
	if !fileTx.committed {
		t.Error("Transaction should be marked as committed after discard")
	}

	if fileTx.changes != nil {
		t.Error("Changes should be nil after discard")
	}

	if fileTx.deletes != nil {
		t.Error("Deletes should be nil after discard")
	}
}

func TestFileStorageEmptyIteration(t *testing.T) {
	tmpDir := t.TempDir()
	storage, _ := NewFileStorage(tmpDir)

	iter := storage.NewIterator(nil)
	defer iter.Release()

	count := 0
	for iter.Next() {
		count++
	}

	if count != 0 {
		t.Errorf("Expected 0 iterations on empty storage, got %d", count)
	}
}

func TestFileStorageConstants(t *testing.T) {
	if TempFileExtension != ".tmp" {
		t.Errorf("Expected TempFileExtension to be '.tmp', got '%s'", TempFileExtension)
	}

	if StateKeyPrefix != "state:" {
		t.Errorf("Expected StateKeyPrefix to be 'state:', got '%s'", StateKeyPrefix)
	}

	if SnapshotKeyPrefix != "snapshot:" {
		t.Errorf("Expected SnapshotKeyPrefix to be 'snapshot:', got '%s'", SnapshotKeyPrefix)
	}
}
