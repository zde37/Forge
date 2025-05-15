package storage

import (
	"bytes"
	"testing"
)

func TestNewMemoryStorage(t *testing.T) {
	storage := NewMemoryStorage()

	if storage == nil {
		t.Fatal("NewMemoryStorage returned nil")
	}

	if storage.data == nil {
		t.Error("Storage data map should not be nil")
	}
}

func TestMemoryStoragePut(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value := []byte("test-value")

	err := storage.Put(key, value)
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	stats := storage.GetStats()
	if stats.Keys != 1 {
		t.Errorf("Expected 1 key, got %d", stats.Keys)
	}

	if stats.Writes != 1 {
		t.Errorf("Expected 1 write, got %d", stats.Writes)
	}
}

func TestMemoryStoragePutNilKey(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Put(nil, []byte("value"))
	if err == nil {
		t.Error("Put should fail with nil key")
	}
}

func TestMemoryStoragePutUpdatesExisting(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value1 := []byte("value1")
	value2 := []byte("value2")

	storage.Put(key, value1)
	storage.Put(key, value2)

	stats := storage.GetStats()
	if stats.Keys != 1 {
		t.Errorf("Expected 1 key after update, got %d", stats.Keys)
	}

	if stats.Writes != 2 {
		t.Errorf("Expected 2 writes, got %d", stats.Writes)
	}
}

func TestMemoryStorageGet(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	expectedValue := []byte("test-value")

	storage.Put(key, expectedValue)

	value, err := storage.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !bytes.Equal(value, expectedValue) {
		t.Errorf("Expected value %s, got %s", expectedValue, value)
	}

	stats := storage.GetStats()
	if stats.Reads != 1 {
		t.Errorf("Expected 1 read, got %d", stats.Reads)
	}
}

func TestMemoryStorageGetNilKey(t *testing.T) {
	storage := NewMemoryStorage()

	_, err := storage.Get(nil)
	if err == nil {
		t.Error("Get should fail with nil key")
	}
}

func TestMemoryStorageGetNotFound(t *testing.T) {
	storage := NewMemoryStorage()

	_, err := storage.Get([]byte("non-existent"))
	if err == nil {
		t.Error("Get should fail for non-existent key")
	}
}

func TestMemoryStorageGetReturnsCopy(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value := []byte("test-value")

	storage.Put(key, value)

	retrieved, _ := storage.Get(key)
	retrieved[0] = 'X' // Modify retrieved value

	// Get again and verify original is unchanged
	original, _ := storage.Get(key)
	if bytes.Equal(original, retrieved) {
		t.Error("Get should return a copy, not the original")
	}

	if original[0] == 'X' {
		t.Error("Modifying returned value should not affect stored value")
	}
}

func TestMemoryStorageDelete(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value := []byte("test-value")

	storage.Put(key, value)
	err := storage.Delete(key)

	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	stats := storage.GetStats()
	if stats.Keys != 0 {
		t.Errorf("Expected 0 keys after delete, got %d", stats.Keys)
	}

	if stats.Deletes != 1 {
		t.Errorf("Expected 1 delete, got %d", stats.Deletes)
	}

	// Verify key is actually deleted
	_, err = storage.Get(key)
	if err == nil {
		t.Error("Get should fail for deleted key")
	}
}

func TestMemoryStorageDeleteNilKey(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Delete(nil)
	if err == nil {
		t.Error("Delete should fail with nil key")
	}
}

func TestMemoryStorageDeleteNonExistent(t *testing.T) {
	storage := NewMemoryStorage()

	// Should not error, just no-op
	err := storage.Delete([]byte("non-existent"))
	if err != nil {
		t.Errorf("Delete of non-existent key should not error: %v", err)
	}
}

func TestMemoryStorageHas(t *testing.T) {
	storage := NewMemoryStorage()

	key := []byte("test-key")
	value := []byte("test-value")

	// Before putting
	exists, err := storage.Has(key)
	if err != nil {
		t.Fatalf("Has failed: %v", err)
	}
	if exists {
		t.Error("Key should not exist before Put")
	}

	// After putting
	storage.Put(key, value)
	exists, err = storage.Has(key)
	if err != nil {
		t.Fatalf("Has failed: %v", err)
	}
	if !exists {
		t.Error("Key should exist after Put")
	}

	// After deleting
	storage.Delete(key)
	exists, err = storage.Has(key)
	if err != nil {
		t.Fatalf("Has failed: %v", err)
	}
	if exists {
		t.Error("Key should not exist after Delete")
	}
}

func TestMemoryStorageHasNilKey(t *testing.T) {
	storage := NewMemoryStorage()

	_, err := storage.Has(nil)
	if err == nil {
		t.Error("Has should fail with nil key")
	}
}

func TestMemoryStorageBatchPut(t *testing.T) {
	storage := NewMemoryStorage()

	items := map[string][]byte{
		"key1": []byte("value1"),
		"key2": []byte("value2"),
		"key3": []byte("value3"),
	}

	err := storage.BatchPut(items)
	if err != nil {
		t.Fatalf("BatchPut failed: %v", err)
	}

	stats := storage.GetStats()
	if stats.Keys != 3 {
		t.Errorf("Expected 3 keys, got %d", stats.Keys)
	}

	if stats.Writes != 3 {
		t.Errorf("Expected 3 writes, got %d", stats.Writes)
	}

	// Verify all items were stored
	for key, expectedValue := range items {
		value, err := storage.Get([]byte(key))
		if err != nil {
			t.Errorf("Failed to get key %s: %v", key, err)
		}
		if !bytes.Equal(value, expectedValue) {
			t.Errorf("Key %s: expected %s, got %s", key, expectedValue, value)
		}
	}
}

func TestMemoryStorageBatchGet(t *testing.T) {
	storage := NewMemoryStorage()

	// Put some data
	storage.Put([]byte("key1"), []byte("value1"))
	storage.Put([]byte("key2"), []byte("value2"))
	storage.Put([]byte("key3"), []byte("value3"))

	keys := [][]byte{
		[]byte("key1"),
		[]byte("key2"),
		[]byte("key3"),
		[]byte("non-existent"),
	}

	result, err := storage.BatchGet(keys)
	if err != nil {
		t.Fatalf("BatchGet failed: %v", err)
	}

	if len(result) != 3 {
		t.Errorf("Expected 3 results, got %d", len(result))
	}

	if !bytes.Equal(result["key1"], []byte("value1")) {
		t.Error("key1 value mismatch")
	}

	if _, exists := result["non-existent"]; exists {
		t.Error("Non-existent key should not be in result")
	}
}

func TestMemoryStorageBatchGetWithNilKeys(t *testing.T) {
	storage := NewMemoryStorage()

	storage.Put([]byte("key1"), []byte("value1"))

	keys := [][]byte{
		[]byte("key1"),
		nil,
		[]byte("key2"),
	}

	result, err := storage.BatchGet(keys)
	if err != nil {
		t.Fatalf("BatchGet failed: %v", err)
	}

	// Should skip nil keys
	if len(result) != 1 {
		t.Errorf("Expected 1 result (nil keys skipped), got %d", len(result))
	}
}

func TestMemoryStorageBatchDelete(t *testing.T) {
	storage := NewMemoryStorage()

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
		t.Fatalf("BatchDelete failed: %v", err)
	}

	stats := storage.GetStats()
	if stats.Keys != 1 {
		t.Errorf("Expected 1 key remaining, got %d", stats.Keys)
	}

	// Verify deletions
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
		t.Error("key3 value mismatch")
	}
}

func TestMemoryStorageIterator(t *testing.T) {
	storage := NewMemoryStorage()

	// Put data in non-sorted order
	storage.Put([]byte("key3"), []byte("value3"))
	storage.Put([]byte("key1"), []byte("value1"))
	storage.Put([]byte("key2"), []byte("value2"))

	iter := storage.NewIterator(nil)
	defer iter.Release()

	count := 0
	keys := []string{}

	for iter.Next() {
		count++
		keys = append(keys, string(iter.Key()))
	}

	if count != 3 {
		t.Errorf("Expected 3 iterations, got %d", count)
	}

	// Verify keys are sorted
	if keys[0] != "key1" || keys[1] != "key2" || keys[2] != "key3" {
		t.Errorf("Keys not sorted correctly: %v", keys)
	}

	if iter.Error() != nil {
		t.Errorf("Iterator should not have error: %v", iter.Error())
	}
}

func TestMemoryStorageIteratorWithPrefix(t *testing.T) {
	storage := NewMemoryStorage()

	storage.Put([]byte("user:1"), []byte("alice"))
	storage.Put([]byte("user:2"), []byte("bob"))
	storage.Put([]byte("post:1"), []byte("hello"))

	iter := storage.NewIterator([]byte("user:"))
	defer iter.Release()

	count := 0
	for iter.Next() {
		count++
		key := string(iter.Key())
		if key != "user:1" && key != "user:2" {
			t.Errorf("Unexpected key in prefix iteration: %s", key)
		}
	}

	if count != 2 {
		t.Errorf("Expected 2 user keys, got %d", count)
	}
}

func TestMemoryStorageIteratorSeek(t *testing.T) {
	storage := NewMemoryStorage()

	storage.Put([]byte("key1"), []byte("value1"))
	storage.Put([]byte("key2"), []byte("value2"))
	storage.Put([]byte("key3"), []byte("value3"))
	storage.Put([]byte("key4"), []byte("value4"))

	iter := storage.NewIterator(nil)
	defer iter.Release()

	// Seek to key2
	found := iter.Seek([]byte("key2"))
	if !found {
		t.Error("Seek should find key >= key2")
	}

	// Next should give us key2
	if !iter.Next() {
		t.Error("Next should return true")
	}

	if string(iter.Key()) != "key2" {
		t.Errorf("Expected key2, got %s", iter.Key())
	}
}

func TestMemoryStorageTransaction(t *testing.T) {
	storage := NewMemoryStorage()

	// Put initial data
	storage.Put([]byte("existing"), []byte("value"))

	tx := storage.BeginTransaction()
	if tx == nil {
		t.Fatal("BeginTransaction returned nil")
	}

	// Put in transaction
	err := tx.Put([]byte("new-key"), []byte("new-value"))
	if err != nil {
		t.Fatalf("Transaction Put failed: %v", err)
	}

	// Verify not visible before commit
	_, err = storage.Get([]byte("new-key"))
	if err == nil {
		t.Error("Transaction changes should not be visible before commit")
	}

	// Commit
	err = tx.Commit()
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Verify visible after commit
	value, err := storage.Get([]byte("new-key"))
	if err != nil {
		t.Fatalf("Get after commit failed: %v", err)
	}

	if !bytes.Equal(value, []byte("new-value")) {
		t.Error("Value mismatch after commit")
	}
}

func TestMemoryStorageTransactionGet(t *testing.T) {
	storage := NewMemoryStorage()

	storage.Put([]byte("key1"), []byte("value1"))

	tx := storage.BeginTransaction()

	// Get existing key
	value, err := tx.Get([]byte("key1"))
	if err != nil {
		t.Fatalf("Transaction Get failed: %v", err)
	}
	if !bytes.Equal(value, []byte("value1")) {
		t.Error("Transaction Get value mismatch")
	}

	// Put new value in transaction
	tx.Put([]byte("key1"), []byte("new-value"))

	// Get should return transaction value
	value, err = tx.Get([]byte("key1"))
	if err != nil {
		t.Fatalf("Transaction Get failed: %v", err)
	}
	if !bytes.Equal(value, []byte("new-value")) {
		t.Error("Transaction should return uncommitted value")
	}
}

func TestMemoryStorageTransactionDelete(t *testing.T) {
	storage := NewMemoryStorage()

	storage.Put([]byte("key1"), []byte("value1"))

	tx := storage.BeginTransaction()

	err := tx.Delete([]byte("key1"))
	if err != nil {
		t.Fatalf("Transaction Delete failed: %v", err)
	}

	// Verify Get in transaction sees deletion
	_, err = tx.Get([]byte("key1"))
	if err == nil {
		t.Error("Transaction Get should fail for deleted key")
	}

	// Commit
	tx.Commit()

	// Verify deletion persisted
	_, err = storage.Get([]byte("key1"))
	if err == nil {
		t.Error("Storage Get should fail for deleted key after commit")
	}
}

func TestMemoryStorageTransactionRollback(t *testing.T) {
	storage := NewMemoryStorage()

	tx := storage.BeginTransaction()

	tx.Put([]byte("key1"), []byte("value1"))
	tx.Put([]byte("key2"), []byte("value2"))

	err := tx.Rollback()
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	// Verify changes were not applied
	_, err = storage.Get([]byte("key1"))
	if err == nil {
		t.Error("Rolled back changes should not be visible")
	}
}

func TestMemoryStorageTransactionDoubleCommit(t *testing.T) {
	storage := NewMemoryStorage()

	tx := storage.BeginTransaction()
	tx.Put([]byte("key1"), []byte("value1"))

	tx.Commit()

	// Second commit should fail
	err := tx.Commit()
	if err == nil {
		t.Error("Second commit should fail")
	}
}

func TestMemoryStorageTransactionPutAfterCommit(t *testing.T) {
	storage := NewMemoryStorage()

	tx := storage.BeginTransaction()
	tx.Commit()

	// Put after commit should fail
	err := tx.Put([]byte("key1"), []byte("value1"))
	if err == nil {
		t.Error("Put after commit should fail")
	}
}

func TestMemoryStorageClose(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Close()
	if err != nil {
		t.Errorf("Close should not error: %v", err)
	}
}

func TestMemoryStorageCompact(t *testing.T) {
	storage := NewMemoryStorage()

	err := storage.Compact()
	if err != nil {
		t.Errorf("Compact should not error: %v", err)
	}

	stats := storage.GetStats()
	if stats.Compactions != 1 {
		t.Errorf("Expected 1 compaction, got %d", stats.Compactions)
	}
}

func TestMemoryStorageGetStats(t *testing.T) {
	storage := NewMemoryStorage()

	storage.Put([]byte("key1"), []byte("value1"))
	storage.Put([]byte("key2"), []byte("value2"))
	storage.Get([]byte("key1"))
	storage.Delete([]byte("key2"))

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

func TestMemoryStorageConcurrentAccess(t *testing.T) {
	storage := NewMemoryStorage()

	done := make(chan bool, 10)

	// Concurrent writes
	for i := 0; i < 5; i++ {
		go func(id int) {
			key := []byte("key" + string(rune('0'+id)))
			value := []byte("value" + string(rune('0'+id)))
			storage.Put(key, value)
			done <- true
		}(i)
	}

	// Concurrent reads
	for i := 0; i < 5; i++ {
		go func(id int) {
			key := []byte("key" + string(rune('0'+id)))
			storage.Get(key)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Should have 5 keys
	stats := storage.GetStats()
	if stats.Keys != 5 {
		t.Errorf("Expected 5 keys after concurrent access, got %d", stats.Keys)
	}
}
