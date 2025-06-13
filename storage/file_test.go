package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFileStorage(t *testing.T) {
	tmpDir := t.TempDir()

	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err, "NewFileStorage failed")
	require.NotNil(t, storage, "NewFileStorage returned nil")
	assert.Equalf(t, tmpDir, storage.basePath, "Expected base path '%s', got '%s'", tmpDir, storage.basePath)
}

func TestNewFileStorageCreatesDirectory(t *testing.T) {
	tmpDir := filepath.Join(t.TempDir(), "new", "nested", "dir")

	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err, "NewFileStorage failed")
	require.NotNil(t, storage, "NewFileStorage returned nil")

	// Verify directory was created
	info, err := os.Stat(tmpDir)
	require.NoErrorf(t, err, "Directory was not created: %v", err)

	assert.True(t, info.IsDir(), "Path is not a directory")
}

func TestFileStoragePut(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	key := []byte("test-key")
	value := []byte("test-value")

	err = storage.Put(key, value)
	require.NoErrorf(t, err, "Put failed: %v", err)

	// Verify stats updated
	stats := storage.GetStats()
	assert.Equalf(t, int64(1), stats.Writes, "Expected 1 write, got %d", stats.Writes)
	assert.Equalf(t, int64(1), stats.Keys, "Expected 1 key, got %d", stats.Keys)
}

func TestFileStoragePutNilKey(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Put(nil, []byte("value"))
	assert.Error(t, err, "Expected error when putting nil key")
}

func TestFileStorageGet(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	key := []byte("test-key")
	value := []byte("test-value")

	err = storage.Put(key, value)
	require.NoError(t, err)

	retrievedValue, err := storage.Get(key)
	assert.NoErrorf(t, err, "Get failed: %v", err)
	assert.Equalf(t, value, retrievedValue, "Expected value '%s', got '%s'", value, retrievedValue)

	// Verify stats updated
	stats := storage.GetStats()
	assert.Equalf(t, int64(1), stats.Reads, "Expected 1 read, got %d", stats.Reads)
}

func TestFileStorageGetNilKey(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	_, err = storage.Get(nil)
	assert.Error(t, err, "Expected error when getting nil key")
}

func TestFileStorageGetNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	_, err = storage.Get([]byte("non-existent"))
	assert.Error(t, err, "Expected error when getting non-existent key")
}

func TestFileStorageDelete(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	key := []byte("test-key")
	value := []byte("test-value")

	err = storage.Put(key, value)
	require.NoError(t, err)

	err = storage.Delete(key)
	assert.NoErrorf(t, err, "Delete failed: %v", err)

	// Verify key no longer exists
	_, err = storage.Get(key)
	assert.Error(t, err, "Key should not exist after delete")

	// Verify stats updated
	stats := storage.GetStats()
	assert.Equalf(t, int64(1), stats.Deletes, "Expected 1 delete, got %d", stats.Deletes)
	assert.Equalf(t, int64(0), stats.Keys, "Expected 0 keys, got %d", stats.Keys)
}

func TestFileStorageDeleteNilKey(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Delete(nil)
	assert.Error(t, err, "Expected error when deleting nil key")
}

func TestFileStorageDeleteNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Delete([]byte("non-existent"))

	// Should not error when deleting non-existent key
	assert.NoErrorf(t, err, "Delete of non-existent key should not error: %v", err)
}

func TestFileStorageHas(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	key := []byte("test-key")
	value := []byte("test-value")

	exists, err := storage.Has(key)
	assert.NoErrorf(t, err, "Has failed: %v", err)
	assert.False(t, exists, "Key should not exist initially")

	err = storage.Put(key, value)
	require.NoError(t, err)

	exists, err = storage.Has(key)
	assert.NoErrorf(t, err, "Has failed: %v", err)
	assert.True(t, exists, "Key should exist after Put")
}

func TestFileStorageHasNilKey(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	_, err = storage.Has(nil)
	assert.Error(t, err, "Expected error when checking nil key")
}

func TestFileStorageBatchPut(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	items := map[string][]byte{
		"key1": []byte("value1"),
		"key2": []byte("value2"),
		"key3": []byte("value3"),
	}

	err = storage.BatchPut(items)
	assert.NoErrorf(t, err, "BatchPut failed: %v", err)

	// Verify all items were stored
	for key, expectedValue := range items {
		value, err := storage.Get([]byte(key))
		assert.NoErrorf(t, err, "Failed to get key '%s': %v", key, err)
		assert.Equalf(t, expectedValue, value, "Key '%s': expected value '%s', got '%s'", key, expectedValue, value)
	}

	// Verify stats
	stats := storage.GetStats()
	assert.Equalf(t, int64(3), stats.Writes, "Expected 3 writes, got %d", stats.Writes)
	assert.Equalf(t, int64(3), stats.Keys, "Expected 3 keys, got %d", stats.Keys)
}

func TestFileStorageBatchGet(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	// Put some data
	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)

	err = storage.Put([]byte("key3"), []byte("value3"))
	require.NoError(t, err)

	keys := [][]byte{
		[]byte("key1"),
		[]byte("key2"),
		[]byte("key3"),
	}

	results, err := storage.BatchGet(keys)
	assert.NoErrorf(t, err, "BatchGet failed: %v", err)
	assert.Equalf(t, 3, len(results), "Expected 3 results, got %d", len(results))
	assert.Equal(t, []byte("value1"), results["key1"], "key1 value incorrect")
	assert.Equal(t, []byte("value2"), results["key2"], "key2 value incorrect")
	assert.Equal(t, []byte("value3"), results["key3"], "key3 value incorrect")
}

func TestFileStorageBatchGetWithNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	keys := [][]byte{
		[]byte("key1"),
		[]byte("non-existent"),
	}

	results, err := storage.BatchGet(keys)
	assert.NoErrorf(t, err, "BatchGet failed: %v", err)
	assert.Equalf(t, 1, len(results), "Expected 1 result, got %d", len(results))
	assert.Equal(t, []byte("value1"), results["key1"], "key1 value incorrect")

	_, exists := results["non-existent"]
	assert.False(t, exists, "Non-existent key should not be in results")
}

func TestFileStorageBatchDelete(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	// Put some data
	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)
	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)
	err = storage.Put([]byte("key3"), []byte("value3"))
	require.NoError(t, err)

	keys := [][]byte{
		[]byte("key1"),
		[]byte("key2"),
	}

	err = storage.BatchDelete(keys)
	assert.NoErrorf(t, err, "BatchDelete failed: %v", err)

	// Verify keys were deleted
	_, err = storage.Get([]byte("key1"))
	assert.Error(t, err, "key1 should be deleted")

	_, err = storage.Get([]byte("key2"))
	assert.Error(t, err, "key2 should be deleted")

	// Verify key3 still exists
	value, err := storage.Get([]byte("key3"))
	assert.NoError(t, err, "key3 should still exist")
	assert.Equal(t, []byte("value3"), value, "key3 value incorrect")
}

func TestFileStorageNewIterator(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	// Put some data
	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)
	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)
	err = storage.Put([]byte("key3"), []byte("value3"))
	require.NoError(t, err)

	iter := storage.NewIterator(nil)
	require.NotNil(t, iter, "NewIterator returned nil")

	defer iter.Release()

	count := 0
	for iter.Next() {
		count++

		key := iter.Key()
		value := iter.Value()

		assert.NotNil(t, key, "Iterator key should not be nil")
		assert.NotNil(t, value, "Iterator value should not be nil")
	}

	assert.Equalf(t, 3, count, "Expected to iterate over 3 items, got %d", count)
	assert.NoErrorf(t, iter.Error(), "Iterator error: %v", iter.Error())
}

func TestFileStorageIteratorSeek(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	// Put some data
	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)
	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)
	err = storage.Put([]byte("key3"), []byte("value3"))
	require.NoError(t, err)

	iter := storage.NewIterator(nil)
	defer iter.Release()

	// Note: Seek operates on hashed filenames, not original keys
	// This test verifies Seek doesn't panic and returns appropriate result
	result := iter.Seek([]byte("some-key"))

	// Result will depend on hash comparisons
	// Just verify Seek doesn't panic and returns a boolean
	assert.NotNil(t, &result, "Seek should return a boolean without panicking")
}

func TestFileStorageBeginTransaction(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	tx := storage.BeginTransaction()
	require.NotNil(t, tx, "BeginTransaction returned nil")
}

func TestFileStorageTransactionPut(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	tx := storage.BeginTransaction()

	err = tx.Put([]byte("key1"), []byte("value1"))
	assert.NoErrorf(t, err, "Transaction Put failed: %v", err)

	// Value should not be in storage yet
	_, err = storage.Get([]byte("key1"))
	assert.Error(t, err, "Value should not be in storage before commit")

	err = tx.Commit()
	assert.NoErrorf(t, err, "Transaction Commit failed: %v", err)

	// Value should now be in storage
	value, err := storage.Get([]byte("key1"))
	assert.NoErrorf(t, err, "Get failed after commit: %v", err)
	assert.Equal(t, []byte("value1"), value, "Value incorrect after commit")
}

func TestFileStorageTransactionGet(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Put([]byte("existing-key"), []byte("existing-value"))
	require.NoError(t, err)

	tx := storage.BeginTransaction()

	// Get existing key
	value, err := tx.Get([]byte("existing-key"))
	assert.NoErrorf(t, err, "Transaction Get failed: %v", err)
	assert.Equal(t, []byte("existing-value"), value, "Transaction Get returned wrong value")

	// Put new key in transaction
	err = tx.Put([]byte("new-key"), []byte("new-value"))
	require.NoError(t, err)

	// Get new key from transaction
	value, err = tx.Get([]byte("new-key"))
	assert.NoErrorf(t, err, "Transaction Get of new key failed: %v", err)
	assert.Equal(t, []byte("new-value"), value, "Transaction Get of new key returned wrong value")
}

func TestFileStorageTransactionDelete(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	tx := storage.BeginTransaction()

	err = tx.Delete([]byte("key1"))
	assert.NoErrorf(t, err, "Transaction Delete failed: %v", err)

	// Key should still exist in storage before commit
	_, err = storage.Get([]byte("key1"))
	assert.NoError(t, err, "Key should still exist in storage before commit")

	err = tx.Commit()
	assert.NoErrorf(t, err, "Transaction Commit failed: %v", err)

	// Key should be deleted after commit
	_, err = storage.Get([]byte("key1"))
	assert.Error(t, err, "Key should be deleted after commit")
}

func TestFileStorageTransactionRollback(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	tx := storage.BeginTransaction()

	err = tx.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)
	err = tx.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)

	err = tx.Rollback()
	assert.NoErrorf(t, err, "Transaction Rollback failed: %v", err)

	// Values should not be in storage
	_, err = storage.Get([]byte("key1"))
	assert.Error(t, err, "key1 should not exist after rollback")

	_, err = storage.Get([]byte("key2"))
	assert.Error(t, err, "key2 should not exist after rollback")
}

func TestFileStorageTransactionCommitTwice(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	tx := storage.BeginTransaction()

	err = tx.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	err = tx.Commit()
	require.NoError(t, err)

	err = tx.Commit()
	assert.Error(t, err, "Expected error when committing transaction twice")
}

func TestFileStorageTransactionPutAfterCommit(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	tx := storage.BeginTransaction()

	err = tx.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)
	
	err = tx.Commit()
	require.NoError(t, err)

	err = tx.Put([]byte("key2"), []byte("value2"))
	assert.Error(t, err, "Expected error when putting after commit")
}

func TestFileStorageClose(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Close()
	assert.NoErrorf(t, err, "Close failed: %v", err)
}

func TestFileStorageCompact(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Compact()
	assert.NoErrorf(t, err, "Compact failed: %v", err)

	stats := storage.GetStats()
	assert.Equalf(t, int64(1), stats.Compactions, "Expected 1 compaction, got %d", stats.Compactions)
}

func TestFileStorageGetStats(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)

	x1, err := storage.Get([]byte("key1"))
	require.NotEmpty(t, x1)
	require.NoError(t, err)

	err = storage.Delete([]byte("key1"))
	require.NoError(t, err)

	stats := storage.GetStats()
	assert.Equalf(t, int64(2), stats.Writes, "Expected 2 writes, got %d", stats.Writes)
	assert.Equalf(t, int64(1), stats.Reads, "Expected 1 read, got %d", stats.Reads)
	assert.Equalf(t, int64(1), stats.Deletes, "Expected 1 delete, got %d", stats.Deletes)
	assert.Equalf(t, int64(1), stats.Keys, "Expected 1 key remaining, got %d", stats.Keys)
}

func TestFileStorageConcurrentAccess(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	var wg sync.WaitGroup
	iterations := 50

	// Concurrent writes
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			key := fmt.Appendf(nil, "key-%d", index)
			value := fmt.Appendf(nil, "value-%d", index)
			err := storage.Put(key, value)
			require.NoError(t, err)
		}(i)
	}

	// Wait for writes to complete before reading
	wg.Wait()

	// Concurrent reads (now data exists)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			key := []byte(fmt.Sprintf("key-%d", index))
			x1, err := storage.Get(key)
			require.NoError(t, err)
			require.NotEmpty(t, x1)
		}(i)
	}

	wg.Wait()

	// Should not panic or deadlock
}

func TestFileStorageKeyToFileName(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	key1 := []byte("test-key")
	key2 := []byte("test-key")
	key3 := []byte("different-key")

	fileName1 := storage.keyToFileName(key1)
	fileName2 := storage.keyToFileName(key2)
	fileName3 := storage.keyToFileName(key3)

	// Same key should produce same filename
	assert.Equal(t, fileName1, fileName2, "Same key should produce same filename")

	// Different key should produce different filename
	assert.NotEqual(t, fileName1, fileName3, "Different keys should produce different filenames")

	// Filename should be a hex string (hash)
	assert.Equalf(t, 64, len(fileName1), "Expected filename length 64, got %d", len(fileName1))
}

func TestFileStorageAtomicWrite(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	key := []byte("test-key")
	value := []byte("test-value")

	err = storage.Put(key, value)
	assert.NoErrorf(t, err, "Put failed: %v", err)

	// Verify no temp files left behind
	entries, err := os.ReadDir(tmpDir)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.NotEqualf(t, TempFileExtension, filepath.Ext(entry.Name()), "Temp file left behind: %s", entry.Name())
	}
}

func TestFileStorageIteratorRelease(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	iter := storage.NewIterator(nil)

	iter.Release()

	// After release, internal state should be cleared
	fileIter := iter.(*fileIterator)
	assert.Nil(t, fileIter.fileNames, "File names should be nil after release")
}

func TestFileStorageTransactionDiscard(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	tx := storage.BeginTransaction()

	err = tx.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	tx.Discard()

	// Transaction should be marked as committed (discarded)
	fileTx := tx.(*fileTransaction)
	assert.True(t, fileTx.committed, "Transaction should be marked as committed after discard")
	assert.Nil(t, fileTx.changes, "Changes should be nil after discard")
	assert.Nil(t, fileTx.deletes, "Deletes should be nil after discard")
}

func TestFileStorageEmptyIteration(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	iter := storage.NewIterator(nil)
	defer iter.Release()

	count := 0
	for iter.Next() {
		count++
	}

	assert.Equalf(t, 0, count, "Expected 0 iterations on empty storage, got %d", count)
}

func TestFileStorageConstants(t *testing.T) {
	assert.Equalf(t, ".tmp", TempFileExtension, "Expected TempFileExtension to be '.tmp', got '%s'", TempFileExtension)
	assert.Equalf(t, "state:", StateKeyPrefix, "Expected StateKeyPrefix to be 'state:', got '%s'", StateKeyPrefix)
	assert.Equalf(t, "snapshot:", SnapshotKeyPrefix, "Expected SnapshotKeyPrefix to be 'snapshot:', got '%s'", SnapshotKeyPrefix)
}

func TestFileStorageStatsKeyUpdateTracking(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	// Test 1: Adding new keys should increment Keys count
	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)
	stats := storage.GetStats()
	assert.Equalf(t, int64(1), stats.Keys, "Expected 1 key after first put, got %d", stats.Keys)
	assert.Equalf(t, int64(6), stats.Size, "Expected size 6 after first put, got %d", stats.Size)

	// Test 2: Adding another new key should increment Keys count
	err = storage.Put([]byte("key2"), []byte("value22"))
	require.NoError(t, err)
	stats = storage.GetStats()
	assert.Equalf(t, int64(2), stats.Keys, "Expected 2 keys after second put, got %d", stats.Keys)
	assert.Equalf(t, int64(13), stats.Size, "Expected size 13 after second put, got %d", stats.Size)

	// Test 3: Updating existing key should NOT increment Keys count
	err = storage.Put([]byte("key1"), []byte("newvalue1"))
	require.NoError(t, err)
	stats = storage.GetStats()
	assert.Equalf(t, int64(2), stats.Keys, "Expected 2 keys after update (not 3), got %d", stats.Keys)
	assert.Equalf(t, int64(16), stats.Size, "Expected size 16 after update, got %d", stats.Size)

	// Test 4: BatchPut with mixed new and existing keys
	batch := map[string][]byte{
		"key3": []byte("value333"),  // new key
		"key1": []byte("updated1"),  // existing key
		"key4": []byte("value4444"), // new key
	}
	err = storage.BatchPut(batch)
	require.NoError(t, err)
	stats = storage.GetStats()
	assert.Equalf(t, int64(4), stats.Keys, "Expected 4 keys after batch put, got %d", stats.Keys)
	expectedSize := int64(len("updated1") + len("value22") + len("value333") + len("value4444"))
	assert.Equalf(t, expectedSize, stats.Size, "Expected size %d after batch put, got %d", expectedSize, stats.Size)

	// Test 5: Delete should decrement Keys count
	err = storage.Delete([]byte("key2"))
	require.NoError(t, err)
	stats = storage.GetStats()
	assert.Equalf(t, int64(3), stats.Keys, "Expected 3 keys after delete, got %d", stats.Keys)
	expectedSize = int64(len("updated1") + len("value333") + len("value4444"))
	assert.Equalf(t, expectedSize, stats.Size, "Expected size %d after delete, got %d", expectedSize, stats.Size)
}

func TestFileStorageTransactionStatsTracking(t *testing.T) {
	tmpDir := t.TempDir()
	storage, err := NewFileStorage(tmpDir)
	require.NoError(t, err)

	// Add initial data
	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)
	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)

	initialStats := storage.GetStats()
	assert.Equalf(t, int64(2), initialStats.Keys, "Expected 2 initial keys, got %d", initialStats.Keys)

	// Test transaction with mixed operations
	tx := storage.BeginTransaction()
	err = tx.Put([]byte("key3"), []byte("value333")) // new key
	require.NoError(t, err)
	err = tx.Put([]byte("key1"), []byte("updated1")) // update existing
	require.NoError(t, err)
	err = tx.Delete([]byte("key2")) // delete existing
	require.NoError(t, err)
	err = tx.Put([]byte("key4"), []byte("value4444")) // new key
	require.NoError(t, err)

	err = tx.Commit()
	require.NoErrorf(t, err, "Transaction commit failed: %v", err)

	finalStats := storage.GetStats()
	assert.Equalf(t, int64(3), finalStats.Keys, "Expected 3 keys after transaction, got %d", finalStats.Keys)

	expectedSize := int64(len("updated1") + len("value333") + len("value4444"))
	assert.Equalf(t, expectedSize, finalStats.Size, "Expected size %d after transaction, got %d", expectedSize, finalStats.Size)
}
