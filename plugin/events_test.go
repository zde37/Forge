package plugin

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewEvent(t *testing.T) {
	event := NewEvent(EventBlockProposed, "test-source", "test-data")

	if event == nil {
		t.Fatal("NewEvent returned nil")
	}

	if event.ID == "" {
		t.Error("Event ID should not be empty")
	}

	if event.Type != EventBlockProposed {
		t.Errorf("Expected type %s, got %s", EventBlockProposed, event.Type)
	}

	if event.Source != "test-source" {
		t.Errorf("Expected source 'test-source', got '%s'", event.Source)
	}

	if event.Data != "test-data" {
		t.Errorf("Expected data 'test-data', got '%v'", event.Data)
	}

	if event.Metadata == nil {
		t.Error("Metadata should not be nil")
	}

	if event.Timestamp.IsZero() {
		t.Error("Timestamp should be set")
	}
}

func TestNewEventBus(t *testing.T) {
	bus := NewEventBus()

	if bus == nil {
		t.Fatal("NewEventBus returned nil")
	}

	if bus.subscriptions == nil {
		t.Error("Subscriptions should not be nil")
	}

	if bus.channels == nil {
		t.Error("Channels should not be nil")
	}

	if bus.metrics == nil {
		t.Error("Metrics should not be nil")
	}

	if bus.historySize != 1000 {
		t.Errorf("Expected history size 1000, got %d", bus.historySize)
	}
}

func TestSubscribe(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	called := false
	handler := func(ctx context.Context, event *Event) error {
		called = true
		return nil
	}

	subID := bus.Subscribe([]EventType{EventBlockProposed}, handler)

	if subID == "" {
		t.Error("Subscription ID should not be empty")
	}

	if !called {
		// Handler not called yet - will be called when event published
	}

	// Verify subscription was created
	stats := bus.metrics.GetStats()
	if stats["active_subscribers"].(uint32) != 1 {
		t.Error("Expected 1 active subscriber")
	}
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

	if subID == "" {
		t.Error("Subscription ID should not be empty")
	}

	event := NewEvent(EventBlockAccepted, "test", nil)
	bus.Publish(event)

	time.Sleep(50 * time.Millisecond)

	if !called.Load() {
		t.Error("Async handler should have been called")
	}
}

func TestUnsubscribe(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	handler := func(ctx context.Context, event *Event) error {
		return nil
	}

	subID := bus.Subscribe([]EventType{EventBlockValidated}, handler)

	err := bus.Unsubscribe(subID)
	if err != nil {
		t.Errorf("Unsubscribe failed: %v", err)
	}

	// Verify subscription was removed
	stats := bus.metrics.GetStats()
	if stats["active_subscribers"].(uint32) != 0 {
		t.Error("Expected 0 active subscribers after unsubscribe")
	}
}

func TestUnsubscribeNonExistent(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	err := bus.Unsubscribe("non-existent-id")
	if err == nil {
		t.Error("Expected error for non-existent subscription")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("Expected 'not found' in error, got: %v", err)
	}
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
	if err != nil {
		t.Errorf("Publish failed: %v", err)
	}

	select {
	case received := <-receivedEvent:
		if received.Type != EventBlockFinalized {
			t.Error("Received event has wrong type")
		}
		if received.Data != "test-data" {
			t.Error("Received event has wrong data")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Event was not received")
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
	bus.Publish(event)

	if count1.Load() != 1 {
		t.Errorf("Handler 1 should be called once, got %d", count1.Load())
	}

	if count2.Load() != 1 {
		t.Errorf("Handler 2 should be called once, got %d", count2.Load())
	}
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
	bus.Publish(event1)

	// This should not pass the filter
	event2 := NewEvent(EventWorkCompleted, "blocked-source", nil)
	bus.Publish(event2)

	if receivedEvents.Load() != 1 {
		t.Errorf("Expected 1 event received, got %d", receivedEvents.Load())
	}
}

func TestGetHistory(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// Publish some events
	for i := 0; i < 5; i++ {
		event := NewEvent(EventDifficultyAdjusted, "test", i)
		bus.Publish(event)
	}

	history := bus.GetHistory(3)

	if len(history) != 3 {
		t.Errorf("Expected 3 events in history, got %d", len(history))
	}

	// Should return most recent events
	if history[len(history)-1].Data.(int) != 4 {
		t.Error("History should return most recent events")
	}
}

func TestGetHistoryLimit(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// Publish 2 events
	for i := 0; i < 2; i++ {
		event := NewEvent(EventPeerConnected, "test", i)
		bus.Publish(event)
	}

	// Request more than available
	history := bus.GetHistory(10)

	if len(history) != 2 {
		t.Errorf("Expected 2 events, got %d", len(history))
	}
}

func TestEventHistorySizeLimit(t *testing.T) {
	bus := NewEventBus()
	defer bus.Close()

	// Publish more events than history size
	for i := 0; i < 1500; i++ {
		event := NewEvent(EventSyncCompleted, "test", i)
		bus.Publish(event)
	}

	bus.mu.RLock()
	historyLen := len(bus.eventHistory)
	bus.mu.RUnlock()

	if historyLen > 1000 {
		t.Errorf("History size should be limited to 1000, got %d", historyLen)
	}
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
	bus.Publish(event)

	wg.Wait() // Wait for handler to start

	// Close should wait for async handlers
	bus.Close()

	// Context should be cancelled
	select {
	case <-bus.ctx.Done():
		// Expected
	default:
		t.Error("Context should be cancelled after Close")
	}
}

func TestEventMetrics(t *testing.T) {
	metrics := NewEventMetrics()

	if metrics == nil {
		t.Fatal("NewEventMetrics returned nil")
	}

	if metrics.eventsByType == nil {
		t.Error("Events by type map should not be nil")
	}

	metrics.EventPublished(EventBlockProposed)
	metrics.EventPublished(EventBlockProposed)
	metrics.EventPublished(EventBlockAccepted)

	stats := metrics.GetStats()

	if stats["total_events"].(uint64) != 3 {
		t.Errorf("Expected 3 total events, got %d", stats["total_events"])
	}

	eventsByType := stats["events_by_type"].(map[EventType]uint64)
	if eventsByType[EventBlockProposed] != 2 {
		t.Error("Expected 2 BlockProposed events")
	}

	if eventsByType[EventBlockAccepted] != 1 {
		t.Error("Expected 1 BlockAccepted event")
	}
}

func TestEventDelivered(t *testing.T) {
	metrics := NewEventMetrics()

	metrics.EventDelivered(EventBlockValidated)
	metrics.EventDelivered(EventBlockValidated)

	stats := metrics.GetStats()

	if stats["delivered_events"].(uint64) != 2 {
		t.Errorf("Expected 2 delivered events, got %d", stats["delivered_events"])
	}
}

func TestEventDeliveryFailed(t *testing.T) {
	metrics := NewEventMetrics()

	metrics.EventDeliveryFailed(EventBlockRejected)

	stats := metrics.GetStats()

	if stats["failed_deliveries"].(uint64) != 1 {
		t.Errorf("Expected 1 failed delivery, got %d", stats["failed_deliveries"])
	}
}

func TestSubscriptionMetrics(t *testing.T) {
	metrics := NewEventMetrics()

	metrics.SubscriptionCreated()
	metrics.SubscriptionCreated()

	stats := metrics.GetStats()

	if stats["subscriptions"].(uint32) != 2 {
		t.Error("Expected 2 subscriptions")
	}

	if stats["active_subscribers"].(uint32) != 2 {
		t.Error("Expected 2 active subscribers")
	}

	metrics.SubscriptionRemoved()

	stats = metrics.GetStats()

	if stats["active_subscribers"].(uint32) != 1 {
		t.Error("Expected 1 active subscriber after removal")
	}

	if stats["subscriptions"].(uint32) != 2 {
		t.Error("Total subscriptions should still be 2")
	}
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

	if err == nil {
		t.Error("Expected error from handler")
	}

	if !strings.Contains(err.Error(), "handler error") {
		t.Errorf("Expected 'handler error' in error, got: %v", err)
	}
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
			t.Error("Panic should have been recovered")
		}
	}()

	bus.Publish(event)

	// Check metrics for failed delivery
	stats := bus.metrics.GetStats()
	if stats["failed_deliveries"].(uint64) != 1 {
		t.Error("Failed delivery should be recorded")
	}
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

	bus.Publish(NewEvent(EventWorkStarted, "test", nil))
	bus.Publish(NewEvent(EventWorkStopped, "test", nil))
	bus.Publish(NewEvent(EventWorkCompleted, "test", nil))

	time.Sleep(50 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if len(receivedTypes) != 3 {
		t.Errorf("Expected 3 events received, got %d", len(receivedTypes))
	}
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
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			event := NewEvent(EventPerformanceMetric, "test", nil)
			bus.Publish(event)
		}()
	}

	wg.Wait()
	time.Sleep(100 * time.Millisecond)

	if received.Load() != 100 {
		t.Errorf("Expected 100 events received, got %d", received.Load())
	}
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
		if et == "" {
			t.Error("Event type should not be empty")
		}
	}
}

func TestGenerateEventID(t *testing.T) {
	id1 := generateEventID()
	id2 := generateEventID()

	if id1 == "" {
		t.Error("Event ID should not be empty")
	}

	if id1 == id2 {
		t.Error("Event IDs should be unique")
	}

	if !strings.HasPrefix(id1, "event-") {
		t.Error("Event ID should start with 'event-'")
	}
}

func TestGenerateSubscriptionID(t *testing.T) {
	id1 := generateSubscriptionID()
	id2 := generateSubscriptionID()

	if id1 == "" {
		t.Error("Subscription ID should not be empty")
	}

	if id1 == id2 {
		t.Error("Subscription IDs should be unique")
	}

	if !strings.HasPrefix(id1, "sub-") {
		t.Error("Subscription ID should start with 'sub-'")
	}
}

func TestStateChangeEvent(t *testing.T) {
	sce := &StateChangeEvent{
		Component: "consensus",
		OldState:  "stopped",
		NewState:  "running",
		Reason:    "user initiated",
	}

	if sce.Component != "consensus" {
		t.Error("Component not set correctly")
	}

	if sce.OldState != "stopped" {
		t.Error("OldState not set correctly")
	}

	if sce.NewState != "running" {
		t.Error("NewState not set correctly")
	}

	if sce.Reason != "user initiated" {
		t.Error("Reason not set correctly")
	}
}
