package storage

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMemoryStorage(t *testing.T) {
	storage := NewMemoryStorage()

	require.NotNil(t, storage, "NewMemoryStorage returned nil")
	assert.NotNil(t, storage.data, "Storage data map should not be nil")
}

func TestMemoryStoragePut(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value := []byte("test-value")

	err := storage.Put(key, value)
	require.NoError(t, err, "Put failed")

	stats := storage.GetStats()
	assert.Equal(t, int64(1), stats.Keys, "Expected 1 key")
	assert.Equal(t, int64(1), stats.Writes, "Expected 1 write")
}

func TestMemoryStoragePutNilKey(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Put(nil, []byte("value"))
	require.Error(t, err, "Put should fail with nil key")
}

func TestMemoryStoragePutUpdatesExisting(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value1 := []byte("value1")
	value2 := []byte("value2")

	err := storage.Put(key, value1)
	require.NoError(t, err)
	err = storage.Put(key, value2)
	require.NoError(t, err)

	stats := storage.GetStats()
	assert.Equal(t, int64(1), stats.Keys, "Expected 1 key after update")
	assert.Equal(t, int64(2), stats.Writes, "Expected 2 writes")
}

func TestMemoryStorageGet(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	expectedValue := []byte("test-value")

	err := storage.Put(key, expectedValue)
	require.NoError(t, err)

	value, err := storage.Get(key)
	require.NoError(t, err, "Get failed")

	assert.True(t, bytes.Equal(value, expectedValue), "Expected value mismatch")

	stats := storage.GetStats()
	assert.Equal(t, int64(1), stats.Reads, "Expected 1 read")
}

func TestMemoryStorageGetNilKey(t *testing.T) {
	storage := NewMemoryStorage()

	_, err := storage.Get(nil)
	require.Error(t, err, "Get should fail with nil key")
}

func TestMemoryStorageGetNotFound(t *testing.T) {
	storage := NewMemoryStorage()

	_, err := storage.Get([]byte("non-existent"))
	require.Error(t, err, "Get should fail for non-existent key")
}

func TestMemoryStorageGetReturnsCopy(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value := []byte("test-value")

	err := storage.Put(key, value)
	require.NoError(t, err)

	retrieved, err := storage.Get(key)
	require.NoError(t, err)
	retrieved[0] = 'X' // Modify retrieved value

	// Get again and verify original is unchanged
	original, _ := storage.Get(key)
	assert.False(t, bytes.Equal(original, retrieved), "Get should return a copy, not the original")
	assert.NotEqual(t, byte('X'), original[0], "Modifying returned value should not affect stored value")
}

func TestMemoryStorageDelete(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value := []byte("test-value")

	err := storage.Put(key, value)
	require.NoError(t, err)

	err = storage.Delete(key)
	require.NoError(t, err)

	require.NoError(t, err, "Delete failed")

	stats := storage.GetStats()
	assert.Equal(t, int64(0), stats.Keys, "Expected 0 keys after delete")
	assert.Equal(t, int64(1), stats.Deletes, "Expected 1 delete")

	// Verify key is actually deleted
	_, err = storage.Get(key)
	require.Error(t, err, "Get should fail for deleted key")
}

func TestMemoryStorageDeleteNilKey(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Delete(nil)
	require.Error(t, err, "Delete should fail with nil key")
}

func TestMemoryStorageDeleteNonExistent(t *testing.T) {
	storage := NewMemoryStorage()

	// Should not error, just no-op
	err := storage.Delete([]byte("non-existent"))
	assert.NoError(t, err, "Delete of non-existent key should not error")
}

func TestMemoryStorageHas(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value := []byte("test-value")

	// Before putting
	exists, err := storage.Has(key)
	require.NoError(t, err, "Has failed")
	assert.False(t, exists, "Key should not exist before Put")

	// After putting
	err = storage.Put(key, value)
	require.NoError(t, err)

	exists, err = storage.Has(key)
	require.NoError(t, err, "Has failed")
	assert.True(t, exists, "Key should exist after Put")

	// After deleting
	err = storage.Delete(key)
	require.NoError(t, err)

	exists, err = storage.Has(key)
	require.NoError(t, err, "Has failed")
	assert.False(t, exists, "Key should not exist after Delete")
}

func TestMemoryStorageHasNilKey(t *testing.T) {
	storage := NewMemoryStorage()

	_, err := storage.Has(nil)
	require.Error(t, err, "Has should fail with nil key")
}

func TestMemoryStorageBatchPut(t *testing.T) {
	storage := NewMemoryStorage()

	items := map[string][]byte{
		"key1": []byte("value1"),
		"key2": []byte("value2"),
		"key3": []byte("value3"),
	}

	err := storage.BatchPut(items)
	require.NoError(t, err, "BatchPut failed")

	stats := storage.GetStats()
	assert.Equal(t, int64(3), stats.Keys, "Expected 3 keys")
	assert.Equal(t, int64(3), stats.Writes, "Expected 3 writes")

	// Verify all items were stored
	for key, expectedValue := range items {
		value, err := storage.Get([]byte(key))
		require.NoErrorf(t, err, "Failed to get key %s", key)
		assert.Equalf(t, expectedValue, value, "Key %s value mismatch", key)
	}
}

func TestMemoryStorageBatchGet(t *testing.T) {
	storage := NewMemoryStorage()

	// Put some data
	err := storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)

	err = storage.Put([]byte("key3"), []byte("value3"))
	require.NoError(t, err)

	keys := [][]byte{
		[]byte("key1"),
		[]byte("key2"),
		[]byte("key3"),
		[]byte("non-existent"),
	}

	result, err := storage.BatchGet(keys)
	require.NoError(t, err, "BatchGet failed")

	assert.Lenf(t, result, 3, "Expected 3 results, got %d", len(result))
	assert.Equal(t, []byte("value1"), result["key1"], "key1 value mismatch")

	_, exists := result["non-existent"]
	assert.False(t, exists, "Non-existent key should not be in result")
}

func TestMemoryStorageBatchGetWithNilKeys(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	keys := [][]byte{
		[]byte("key1"),
		nil,
		[]byte("key2"),
	}

	result, err := storage.BatchGet(keys)
	require.NoError(t, err, "BatchGet failed")

	// Should skip nil keys
	assert.Lenf(t, result, 1, "Expected 1 result (nil keys skipped), got %d", len(result))
}

func TestMemoryStorageBatchDelete(t *testing.T) {
	storage := NewMemoryStorage()

	// Put some data
	err := storage.Put([]byte("key1"), []byte("value1"))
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
	require.NoError(t, err, "BatchDelete failed")

	stats := storage.GetStats()
	assert.Equalf(t, int64(1), stats.Keys, "Expected 1 key remaining, got %d", stats.Keys)

	// Verify deletions
	_, err = storage.Get([]byte("key1"))
	assert.Error(t, err, "key1 should be deleted")

	_, err = storage.Get([]byte("key2"))
	assert.Error(t, err, "key2 should be deleted")

	// Verify key3 still exists
	value, err := storage.Get([]byte("key3"))
	require.NoError(t, err, "key3 should still exist")
	assert.Equal(t, []byte("value3"), value, "key3 value mismatch")
}

func TestMemoryStorageIterator(t *testing.T) {
	storage := NewMemoryStorage()

	// Put data in non-sorted order
	err := storage.Put([]byte("key3"), []byte("value3"))
	require.NoError(t, err)

	err = storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)

	iter := storage.NewIterator(nil)
	defer iter.Release()

	count := 0
	keys := []string{}

	for iter.Next() {
		count++
		keys = append(keys, string(iter.Key()))
	}

	assert.Equalf(t, 3, count, "Expected 3 iterations, got %d", count)

	// Verify keys are sorted
	expected := []string{"key1", "key2", "key3"}
	assert.Equalf(t, expected, keys, "Keys not sorted correctly: %v", keys)

	assert.NoErrorf(t, iter.Error(), "Iterator should not have error: %v", iter.Error())
}

func TestMemoryStorageIteratorWithPrefix(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Put([]byte("user:1"), []byte("alice"))
	require.NoError(t, err)

	err = storage.Put([]byte("user:2"), []byte("bob"))
	require.NoError(t, err)

	err = storage.Put([]byte("post:1"), []byte("hello"))
	require.NoError(t, err)

	iter := storage.NewIterator([]byte("user:"))
	defer iter.Release()

	count := 0
	for iter.Next() {
		count++
		key := string(iter.Key())
		assert.Containsf(t, []string{"user:1", "user:2"}, key, "Unexpected key in prefix iteration: %s", key)
	}

	assert.Equalf(t, 2, count, "Expected 2 user keys, got %d", count)
}

func TestMemoryStorageIteratorSeek(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)

	err = storage.Put([]byte("key3"), []byte("value3"))
	require.NoError(t, err)

	err = storage.Put([]byte("key4"), []byte("value4"))
	require.NoError(t, err)

	iter := storage.NewIterator(nil)
	defer iter.Release()

	// Seek to key2
	found := iter.Seek([]byte("key2"))
	assert.True(t, found, "Seek should find key >= key2")

	// Next should give us key2
	assert.True(t, iter.Next(), "Next should return true")

	assert.Equalf(t, "key2", string(iter.Key()), "Expected key2, got %s", iter.Key())
}

func TestMemoryStorageTransaction(t *testing.T) {
	storage := NewMemoryStorage()

	// Put initial data
	err := storage.Put([]byte("existing"), []byte("value"))
	require.NoError(t, err)

	tx := storage.BeginTransaction()
	require.NotNil(t, tx, "BeginTransaction returned nil")

	// Put in transaction
	err = tx.Put([]byte("new-key"), []byte("new-value"))
	require.NoError(t, err, "Transaction Put failed")

	// Verify not visible before commit
	_, err = storage.Get([]byte("new-key"))
	assert.Error(t, err, "Transaction changes should not be visible before commit")

	// Commit
	err = tx.Commit()
	require.NoError(t, err, "Commit failed")

	// Verify visible after commit
	value, err := storage.Get([]byte("new-key"))
	require.NoError(t, err, "Get after commit failed")

	assert.Equal(t, []byte("new-value"), value, "Value mismatch after commit")
}

func TestMemoryStorageTransactionGet(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	tx := storage.BeginTransaction()

	// Get existing key
	value, err := tx.Get([]byte("key1"))
	require.NoError(t, err, "Transaction Get failed")
	assert.Equal(t, []byte("value1"), value, "Transaction Get value mismatch")

	// Put new value in transaction
	err = tx.Put([]byte("key1"), []byte("new-value"))
	require.NoError(t, err)

	// Get should return transaction value
	value, err = tx.Get([]byte("key1"))
	require.NoError(t, err, "Transaction Get failed")
	assert.Equal(t, []byte("new-value"), value, "Transaction should return uncommitted value")
}

func TestMemoryStorageTransactionDelete(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	tx := storage.BeginTransaction()

	err = tx.Delete([]byte("key1"))
	require.NoError(t, err, "Transaction Delete failed")

	// Verify Get in transaction sees deletion
	_, err = tx.Get([]byte("key1"))
	assert.Error(t, err, "Transaction Get should fail for deleted key")

	// Commit
	err = tx.Commit()
	require.NoError(t, err)

	// Verify deletion persisted
	_, err = storage.Get([]byte("key1"))
	assert.Error(t, err, "Storage Get should fail for deleted key after commit")
}

func TestMemoryStorageTransactionRollback(t *testing.T) {
	storage := NewMemoryStorage()

	tx := storage.BeginTransaction()

	err := tx.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	err = tx.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)

	err = tx.Rollback()
	require.NoError(t, err, "Rollback failed")

	// Verify changes were not applied
	_, err = storage.Get([]byte("key1"))
	assert.Error(t, err, "Rolled back changes should not be visible")
}

func TestMemoryStorageTransactionDoubleCommit(t *testing.T) {
	storage := NewMemoryStorage()

	tx := storage.BeginTransaction()
	err := tx.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	err = tx.Commit()
	require.NoError(t, err)

	// Second commit should fail
	err = tx.Commit()
	assert.Error(t, err, "Second commit should fail")
}

func TestMemoryStorageTransactionPutAfterCommit(t *testing.T) {
	storage := NewMemoryStorage()

	tx := storage.BeginTransaction()
	err := tx.Commit()
	require.NoError(t, err)

	// Put after commit should fail
	err = tx.Put([]byte("key1"), []byte("value1"))
	require.Error(t, err, "Put after commit should fail")
}

func TestMemoryStorageClose(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Close()
	assert.NoErrorf(t, err, "Close should not error: %v", err)
}

func TestMemoryStorageCompact(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Compact()
	assert.NoErrorf(t, err, "Compact should not error: %v", err)

	stats := storage.GetStats()
	assert.Equalf(t, int64(1), stats.Compactions, "Expected 1 compaction, got %d", stats.Compactions)
}

func TestMemoryStorageGetStats(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Put([]byte("key1"), []byte("value1"))
	require.NoError(t, err)

	err = storage.Put([]byte("key2"), []byte("value2"))
	require.NoError(t, err)

	x1, err := storage.Get([]byte("key1"))
	require.NotEmpty(t, x1)
	require.NoError(t, err)

	err = storage.Delete([]byte("key2"))
	require.NoError(t, err)

	stats := storage.GetStats()

	assert.Equalf(t, int64(2), stats.Writes, "Expected 2 writes, got %d", stats.Writes)
	assert.Equalf(t, int64(1), stats.Reads, "Expected 1 read, got %d", stats.Reads)
	assert.Equalf(t, int64(1), stats.Deletes, "Expected 1 delete, got %d", stats.Deletes)
	assert.Equalf(t, int64(1), stats.Keys, "Expected 1 key remaining, got %d", stats.Keys)
}

func TestMemoryStorageConcurrentAccess(t *testing.T) {
	storage := NewMemoryStorage()

	done := make(chan bool, 10)

	// Concurrent writes
	for i := 0; i < 5; i++ {
		go func(id int) {
			key := []byte("key" + string(rune('0'+id)))
			value := []byte("value" + string(rune('0'+id)))
			err := storage.Put(key, value)
			require.NoError(t, err)
			done <- true
		}(i)
	}

	// Wait for writes to complete
	for i := 0; i < 5; i++ {
		<-done
	}

	// Concurrent reads (now data exists)
	for i := 0; i < 5; i++ {
		go func(id int) {
			key := []byte("key" + string(rune('0'+id)))
			x1, err := storage.Get(key)
			require.NoError(t, err)
			require.NotEmpty(t, x1)
			done <- true
		}(i)
	}

	// Wait for reads to complete
	for i := 0; i < 5; i++ {
		<-done
	}

	// Should have 5 keys
	stats := storage.GetStats()
	assert.Equalf(t, int64(5), stats.Keys, "Expected 5 keys after concurrent access, got %d", stats.Keys)
}
