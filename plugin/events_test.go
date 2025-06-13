package plugin

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEvent(t *testing.T) {
	event := NewEvent(EventBlockProposed, "test-source", "test-data")

	require.NotNil(t, event, "NewEvent returned nil")
	assert.NotEmpty(t, event.ID, "Event ID should not be empty")
	assert.Equal(t, EventBlockProposed, event.Type, "Expected type mismatch")
	assert.Equal(t, "test-source", event.Source, "Expected source mismatch")
	assert.Equal(t, "test-data", event.Data, "Expected data mismatch")
	assert.NotNil(t, event.Metadata, "Metadata should not be nil")
	assert.False(t, event.Timestamp.IsZero(), "Timestamp should be set")
}

func TestNewEventBus(t *testing.T) {
	bus := NewEventBus()

	require.NotNil(t, bus, "NewEventBus returned nil")
	assert.NotNil(t, bus.subscriptions, "Subscriptions should not be nil")
	assert.NotNil(t, bus.channels, "Channels should not be nil")
	assert.NotNil(t, bus.metrics, "Metrics should not be nil")
	assert.Equal(t, 1000, bus.historySize, "Expected history size 1000")
}

func TestSubscribe(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	called := false
	handler := func(ctx context.Context, event *Event) error {
		called = true
		return nil
	}
	_ = called

	subID := bus.Subscribe([]EventType{EventBlockProposed}, handler)

	assert.NotEmpty(t, subID, "Subscription ID should not be empty")

	// Handler not called yet - will be called when event published
	// Verify subscription was created
	stats := bus.metrics.GetStats()
	assert.Equal(t, uint32(1), stats["active_subscribers"].(uint32), "Expected 1 active subscriber")
}

func TestSubscribeAsync(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	var called atomic.Bool
	handler := func(ctx context.Context, event *Event) error {
		called.Store(true)
		return nil
	}

	subID := bus.SubscribeAsync([]EventType{EventBlockAccepted}, handler)

	assert.NotEmpty(t, subID, "Subscription ID should not be empty")

	event := NewEvent(EventBlockAccepted, "test", nil)
	err := bus.Publish(event)
	require.NoError(t, err)

	time.Sleep(50 * time.Millisecond)

	assert.True(t, called.Load(), "Async handler should have been called")
}

func TestUnsubscribe(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	handler := func(ctx context.Context, event *Event) error {
		return nil
	}

	subID := bus.Subscribe([]EventType{EventBlockValidated}, handler)

	err := bus.Unsubscribe(subID)
	require.NoError(t, err, "Unsubscribe failed")

	// Verify subscription was removed
	stats := bus.metrics.GetStats()
	assert.Equal(t, uint32(0), stats["active_subscribers"].(uint32), "Expected 0 active subscribers after unsubscribe")
}

func TestUnsubscribeNonExistent(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	err := bus.Unsubscribe("non-existent-id")
	assert.Error(t, err, "Expected error for non-existent subscription")

	assert.Contains(t, err.Error(), "not found", "Expected 'not found' in error message")
}

func TestPublish(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	receivedEvent := make(chan *Event, 1)
	handler := func(ctx context.Context, event *Event) error {
		receivedEvent <- event
		return nil
	}

	bus.Subscribe([]EventType{EventBlockFinalized}, handler)

	event := NewEvent(EventBlockFinalized, "test-source", "test-data")
	err := bus.Publish(event)
	require.NoError(t, err, "Publish failed")

	select {
	case received := <-receivedEvent:
		assert.Equal(t, EventBlockFinalized, received.Type, "Received event has wrong type")
		assert.Equal(t, "test-data", received.Data, "Received event has wrong data")
	case <-time.After(100 * time.Millisecond):
		assert.Fail(t, "Event was not received")
	}
}

func TestPublishMultipleSubscribers(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	var count1, count2 atomic.Int32

	handler1 := func(ctx context.Context, event *Event) error {
		count1.Add(1)
		return nil
	}

	handler2 := func(ctx context.Context, event *Event) error {
		count2.Add(1)
		return nil
	}

	bus.Subscribe([]EventType{EventConsensusStarted}, handler1)
	bus.Subscribe([]EventType{EventConsensusStarted}, handler2)

	event := NewEvent(EventConsensusStarted, "test", nil)
	err := bus.Publish(event)
	require.NoError(t, err, "Publish failed")

	assert.Equal(t, int32(1), count1.Load(), "Handler 1 should be called once")
	assert.Equal(t, int32(1), count2.Load(), "Handler 2 should be called once")
}

func TestSubscribeWithFilter(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	var receivedEvents atomic.Int32

	filter := func(event *Event) bool {
		return event.Source == "allowed-source"
	}

	handler := func(ctx context.Context, event *Event) error {
		receivedEvents.Add(1)
		return nil
	}

	bus.SubscribeWithFilter([]EventType{EventWorkCompleted}, handler, filter, false)

	// This should pass the filter
	event1 := NewEvent(EventWorkCompleted, "allowed-source", nil)
	err := bus.Publish(event1)
	require.NoError(t, err, "Publish failed")

	// This should not pass the filter
	event2 := NewEvent(EventWorkCompleted, "blocked-source", nil)
	err = bus.Publish(event2)
	require.NoError(t, err, "Publish failed")

	assert.Equal(t, int32(1), receivedEvents.Load(), "Expected 1 event received")
}

func TestGetHistory(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// Publish some events
	for i := range 5 {
		event := NewEvent(EventDifficultyAdjusted, "test", i)
		err := bus.Publish(event)
		require.NoError(t, err)
	}

	history := bus.GetHistory(3)

	assert.Len(t, history, 3, "Expected 3 events in history")

	// Should return most recent events
	assert.Equal(t, 4, history[len(history)-1].Data.(int), "History should return most recent events")
}

func TestGetHistoryLimit(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// Publish 2 events
	for i := range 2 {
		event := NewEvent(EventPeerConnected, "test", i)
		err := bus.Publish(event)
		require.NoError(t, err)
	}

	// Request more than available
	history := bus.GetHistory(10)

	assert.Len(t, history, 2, "Expected 2 events")
}

func TestEventHistorySizeLimit(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// Publish more events than history size
	for i := range 1500 {
		event := NewEvent(EventSyncCompleted, "test", i)
		err := bus.Publish(event)
		require.NoError(t, err)
	}

	bus.mu.RLock()
	historyLen := len(bus.eventHistory)
	bus.mu.RUnlock()

	assert.LessOrEqual(t, historyLen, 1000, "History size should be limited to 1000")
}

func TestClose(t *testing.T) {
	bus := NewEventBus()

	// Start some async handlers
	var wg sync.WaitGroup
	wg.Add(1)

	handler := func(ctx context.Context, event *Event) error {
		wg.Done()
		time.Sleep(50 * time.Millisecond)
		return nil
	}

	bus.SubscribeAsync([]EventType{EventHighLatency}, handler)

	event := NewEvent(EventHighLatency, "test", nil)
	err := bus.Publish(event)
	require.NoError(t, err)

	wg.Wait() // Wait for handler to start

	// Close should wait for async handlers
	bus.Close()

	// Context should be cancelled
	select {
	case <-bus.ctx.Done():
		// Expected
	default:
		assert.Fail(t, "Context should be cancelled after Close")
	}
}

func TestEventMetrics(t *testing.T) {
	metrics := NewEventMetrics()

	require.NotNil(t, metrics, "NewEventMetrics returned nil")

	assert.NotNil(t, metrics.eventsByType, "Events by type map should not be nil")

	metrics.EventPublished(EventBlockProposed)
	metrics.EventPublished(EventBlockProposed)
	metrics.EventPublished(EventBlockAccepted)

	stats := metrics.GetStats()

	assert.Equal(t, uint64(3), stats["total_events"].(uint64), "Expected 3 total events")

	eventsByType := stats["events_by_type"].(map[EventType]uint64)
	assert.Equal(t, uint64(2), eventsByType[EventBlockProposed], "Expected 2 BlockProposed events")
	assert.Equal(t, uint64(1), eventsByType[EventBlockAccepted], "Expected 1 BlockAccepted event")
}

func TestEventDelivered(t *testing.T) {
	metrics := NewEventMetrics()

	metrics.EventDelivered(EventBlockValidated)
	metrics.EventDelivered(EventBlockValidated)

	stats := metrics.GetStats()

	assert.Equal(t, uint64(2), stats["delivered_events"].(uint64), "Expected 2 delivered events")
}

func TestEventDeliveryFailed(t *testing.T) {
	metrics := NewEventMetrics()

	metrics.EventDeliveryFailed(EventBlockRejected)

	stats := metrics.GetStats()

	assert.Equal(t, uint64(1), stats["failed_deliveries"].(uint64), "Expected 1 failed delivery")
}

func TestSubscriptionMetrics(t *testing.T) {
	metrics := NewEventMetrics()

	metrics.SubscriptionCreated()
	metrics.SubscriptionCreated()

	stats := metrics.GetStats()

	assert.Equal(t, uint32(2), stats["subscriptions"].(uint32), "Expected 2 subscriptions")
	assert.Equal(t, uint32(2), stats["active_subscribers"].(uint32), "Expected 2 active subscribers")

	metrics.SubscriptionRemoved()

	stats = metrics.GetStats()

	assert.Equal(t, uint32(1), stats["active_subscribers"].(uint32), "Expected 1 active subscriber after removal")
	assert.Equal(t, uint32(2), stats["subscriptions"].(uint32), "Total subscriptions should still be 2")
}

func TestHandlerError(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	handler := func(ctx context.Context, event *Event) error {
		return fmt.Errorf("handler error")
	}

	bus.Subscribe([]EventType{EventConsensusError}, handler)

	event := NewEvent(EventConsensusError, "test", nil)
	err := bus.Publish(event)

	assert.Error(t, err, "Expected error from handler")
	assert.Contains(t, err.Error(), "handler error", "Expected 'handler error' in error message")
}

func TestHandlerPanic(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	handler := func(ctx context.Context, event *Event) error {
		panic("test panic")
	}

	bus.Subscribe([]EventType{EventResourceWarning}, handler)

	event := NewEvent(EventResourceWarning, "test", nil)

	// Should not panic - should be recovered
	defer func() {
		if r := recover(); r != nil {
			assert.Fail(t, "Panic should have been recovered")
		}
	}()

	err := bus.Publish(event)
	require.NoError(t, err)

	// Check metrics for failed delivery
	stats := bus.metrics.GetStats()
	assert.Equal(t, uint64(1), stats["failed_deliveries"].(uint64), "Failed delivery should be recorded")
}

func TestMultipleEventTypes(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	var receivedTypes []EventType
	var mu sync.Mutex

	handler := func(ctx context.Context, event *Event) error {
		mu.Lock()
		receivedTypes = append(receivedTypes, event.Type)
		mu.Unlock()
		return nil
	}

	// Subscribe to multiple event types
	bus.Subscribe([]EventType{EventWorkStarted, EventWorkStopped, EventWorkCompleted}, handler)

	err := bus.Publish(NewEvent(EventWorkStarted, "test", nil))
	require.NoError(t, err)
	err = bus.Publish(NewEvent(EventWorkStopped, "test", nil))
	require.NoError(t, err)
	err = bus.Publish(NewEvent(EventWorkCompleted, "test", nil))
	require.NoError(t, err)

	time.Sleep(50 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	assert.Len(t, receivedTypes, 3, "Expected 3 events received")
}

func TestConcurrentPublish(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	var received atomic.Int32

	handler := func(ctx context.Context, event *Event) error {
		received.Add(1)
		return nil
	}

	bus.SubscribeAsync([]EventType{EventPerformanceMetric}, handler)

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			event := NewEvent(EventPerformanceMetric, "test", nil)
			err := bus.Publish(event)
		require.NoError(t, err)
		}()
	}

	wg.Wait()
	time.Sleep(100 * time.Millisecond)

	assert.Equal(t, int32(100), received.Load(), "Expected 100 events received")
}

func TestEventTypeConstants(t *testing.T) {
	eventTypes := []EventType{
		EventStateChanged,
		EventConfigUpdated,
		EventPluginRegistered,
		EventPluginUnregistered,
		EventConsensusStarted,
		EventConsensusStopped,
		EventConsensusError,
		EventBlockProposed,
		EventBlockValidated,
		EventBlockAccepted,
		EventBlockRejected,
		EventBlockFinalized,
		EventWorkStarted,
		EventWorkStopped,
		EventWorkCompleted,
		EventSolutionFound,
		EventThroughputUpdate,
		EventDifficultyAdjusted,
		EventTargetUpdated,
		EventPeerConnected,
		EventPeerDisconnected,
		EventSyncStarted,
		EventSyncCompleted,
		EventHighLatency,
		EventResourceWarning,
		EventPerformanceMetric,
	}

	for _, et := range eventTypes {
		assert.NotEmpty(t, et, "Event type should not be empty")
	}
}

func TestGenerateEventID(t *testing.T) {
	id1 := generateEventID()
	id2 := generateEventID()

	assert.NotEmpty(t, id1, "Event ID should not be empty")
	assert.NotEqual(t, id1, id2, "Event IDs should be unique")
	assert.True(t, strings.HasPrefix(id1, "event-"), "Event ID should start with 'event-'")
}

func TestGenerateSubscriptionID(t *testing.T) {
	id1 := generateSubscriptionID()
	id2 := generateSubscriptionID()

	assert.NotEmpty(t, id1, "Subscription ID should not be empty")
	assert.NotEqual(t, id1, id2, "Subscription IDs should be unique")
	assert.True(t, strings.HasPrefix(id1, "sub-"), "Subscription ID should start with 'sub-'")
}

func TestStateChangeEvent(t *testing.T) {
	sce := &StateChangeEvent{
		Component: "consensus",
		OldState:  "stopped",
		NewState:  "running",
		Reason:    "user initiated",
	}

	assert.Equal(t, "consensus", sce.Component, "Component not set correctly")
	assert.Equal(t, "stopped", sce.OldState, "OldState not set correctly")
	assert.Equal(t, "running", sce.NewState, "NewState not set correctly")
	assert.Equal(t, "user initiated", sce.Reason, "Reason not set correctly")
}
