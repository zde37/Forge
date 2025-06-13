package plugin

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// EventType represents the type of event
type EventType string

const (
	// State change events
	EventStateChanged       EventType = "state_changed"
	EventConfigUpdated      EventType = "config_updated"
	EventPluginRegistered   EventType = "plugin_registered"
	EventPluginUnregistered EventType = "plugin_unregistered"

	// Consensus events
	EventConsensusStarted EventType = "consensus_started"
	EventConsensusStopped EventType = "consensus_stopped"
	EventConsensusError   EventType = "consensus_error"

	// Block events
	EventBlockProposed  EventType = "block_proposed"
	EventBlockValidated EventType = "block_validated"
	EventBlockAccepted  EventType = "block_accepted"
	EventBlockRejected  EventType = "block_rejected"
	EventBlockFinalized EventType = "block_finalized"

	// Worker events (consensus work processing)
	EventWorkStarted      EventType = "work_started"
	EventWorkStopped      EventType = "work_stopped"
	EventWorkCompleted    EventType = "work_completed"
	EventSolutionFound    EventType = "solution_found"
	EventThroughputUpdate EventType = "throughput_update"

	// Difficulty events
	EventDifficultyAdjusted EventType = "difficulty_adjusted"
	EventTargetUpdated      EventType = "target_updated"

	// Network events
	EventPeerConnected    EventType = "peer_connected"
	EventPeerDisconnected EventType = "peer_disconnected"
	EventSyncStarted      EventType = "sync_started"
	EventSyncCompleted    EventType = "sync_completed"

	// Performance events
	EventHighLatency       EventType = "high_latency"
	EventResourceWarning   EventType = "resource_warning"
	EventPerformanceMetric EventType = "performance_metric"
)

// Event represents a consensus event
type Event struct {
	ID        string         `json:"id"`
	Type      EventType      `json:"type"`
	Source    string         `json:"source"`
	Timestamp time.Time      `json:"timestamp"`
	Data      any            `json:"data"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// NewEvent creates a new event
func NewEvent(eventType EventType, source string, data any) *Event {
	return &Event{
		ID:        generateEventID(),
		Type:      eventType,
		Source:    source,
		Timestamp: time.Now(),
		Data:      data,
		Metadata:  make(map[string]any),
	}
}

// EventHandler handles events
type EventHandler func(ctx context.Context, event *Event) error

// Subscription represents an event subscription
type Subscription struct {
	id         string
	eventTypes []EventType
	handler    EventHandler
	filter     EventFilter
	async      bool
}

// EventFilter filters events before delivery
type EventFilter func(event *Event) bool

// EventBus manages event publishing and subscriptions
type EventBus struct {
	mu            sync.RWMutex
	subscriptions map[string]*Subscription
	channels      map[EventType][]string // event type to subscription IDs
	eventHistory  []*Event
	historySize   int
	metrics       *EventMetrics
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
}

// NewEventBus creates a new event bus
func NewEventBus() *EventBus {
	ctx, cancel := context.WithCancel(context.Background())
	return &EventBus{
		subscriptions: make(map[string]*Subscription),
		channels:      make(map[EventType][]string),
		eventHistory:  make([]*Event, 0),
		historySize:   1000, // Keep last 1000 events
		metrics:       NewEventMetrics(),
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Subscribe registers a handler for specific event types
func (eb *EventBus) Subscribe(eventTypes []EventType, handler EventHandler) string {
	return eb.SubscribeWithFilter(eventTypes, handler, nil, false)
}

// SubscribeAsync registers an async handler for specific event types
func (eb *EventBus) SubscribeAsync(eventTypes []EventType, handler EventHandler) string {
	return eb.SubscribeWithFilter(eventTypes, handler, nil, true)
}

// SubscribeWithFilter registers a handler with a filter
func (eb *EventBus) SubscribeWithFilter(eventTypes []EventType, handler EventHandler, filter EventFilter, async bool) string {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	sub := &Subscription{
		id:         generateSubscriptionID(),
		eventTypes: eventTypes,
		handler:    handler,
		filter:     filter,
		async:      async,
	}

	eb.subscriptions[sub.id] = sub

	// Update channels
	for _, eventType := range eventTypes {
		eb.channels[eventType] = append(eb.channels[eventType], sub.id)
	}

	eb.metrics.SubscriptionCreated()
	return sub.id
}

// Unsubscribe removes a subscription
func (eb *EventBus) Unsubscribe(subscriptionID string) error {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	sub, exists := eb.subscriptions[subscriptionID]
	if !exists {
		return fmt.Errorf("subscription '%s' not found", subscriptionID)
	}

	// Remove from channels
	for _, eventType := range sub.eventTypes {
		subs := eb.channels[eventType]
		for i, id := range subs {
			if id == subscriptionID {
				eb.channels[eventType] = append(subs[:i], subs[i+1:]...)
				break
			}
		}
	}

	delete(eb.subscriptions, subscriptionID)
	eb.metrics.SubscriptionRemoved()
	return nil
}

// Publish sends an event to all subscribers
func (eb *EventBus) Publish(event *Event) error {
	eb.mu.RLock()
	subIDs := eb.channels[event.Type]
	subs := make([]*Subscription, 0, len(subIDs))
	for _, id := range subIDs {
		if sub := eb.subscriptions[id]; sub != nil {
			subs = append(subs, sub)
		}
	}
	eb.mu.RUnlock()

	// Add to history
	eb.addToHistory(event)
	eb.metrics.EventPublished(event.Type)

	// Deliver to subscribers
	for _, sub := range subs {
		// Apply filter if present
		if sub.filter != nil && !sub.filter(event) {
			continue
		}

		if sub.async {
			// Async delivery
			eb.wg.Add(1)
			go func(s *Subscription, e *Event) {
				defer eb.wg.Done()
				_ = eb.deliverEvent(s, e) // Async errors are logged internally
			}(sub, event)
		} else {
			// Sync delivery
			if err := eb.deliverEvent(sub, event); err != nil {
				return err
			}
		}
	}

	return nil
}

// deliverEvent delivers an event to a subscription
func (eb *EventBus) deliverEvent(sub *Subscription, event *Event) error {
	defer func() {
		if r := recover(); r != nil {
			eb.metrics.EventDeliveryFailed(event.Type)
		}
	}()

	if err := sub.handler(eb.ctx, event); err != nil {
		eb.metrics.EventDeliveryFailed(event.Type)
		return fmt.Errorf("handler error for subscription '%s': %w", sub.id, err)
	}

	eb.metrics.EventDelivered(event.Type)
	return nil
}

// GetHistory returns recent events
func (eb *EventBus) GetHistory(limit int) []*Event {
	eb.mu.RLock()
	defer eb.mu.RUnlock()

	if limit <= 0 || limit > len(eb.eventHistory) {
		limit = len(eb.eventHistory)
	}

	result := make([]*Event, limit)
	start := len(eb.eventHistory) - limit
	copy(result, eb.eventHistory[start:])
	return result
}

// addToHistory adds an event to the history buffer
func (eb *EventBus) addToHistory(event *Event) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.eventHistory = append(eb.eventHistory, event)
	if len(eb.eventHistory) > eb.historySize {
		// Remove oldest events
		eb.eventHistory = eb.eventHistory[len(eb.eventHistory)-eb.historySize:]
	}
}

// GetMetrics returns event bus metrics
func (eb *EventBus) GetMetrics() *EventMetrics {
	return eb.metrics
}

// Close shuts down the event bus
func (eb *EventBus) Close() {
	eb.cancel()
	eb.wg.Wait()
}

// EventMetrics tracks event bus statistics
type EventMetrics struct {
	mu                sync.RWMutex
	totalEvents       uint64
	eventsByType      map[EventType]uint64
	deliveredEvents   uint64
	failedDeliveries  uint64
	subscriptions     uint32
	activeSubscribers uint32
}

// NewEventMetrics creates new metrics tracker
func NewEventMetrics() *EventMetrics {
	return &EventMetrics{
		eventsByType: make(map[EventType]uint64),
	}
}

func (m *EventMetrics) EventPublished(eventType EventType) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.totalEvents++
	m.eventsByType[eventType]++
}

func (m *EventMetrics) EventDelivered(eventType EventType) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deliveredEvents++
}

func (m *EventMetrics) EventDeliveryFailed(eventType EventType) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failedDeliveries++
}

func (m *EventMetrics) SubscriptionCreated() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subscriptions++
	m.activeSubscribers++
}

func (m *EventMetrics) SubscriptionRemoved() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.activeSubscribers--
}

// GetStats returns current metrics
func (m *EventMetrics) GetStats() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return map[string]any{
		"total_events":       m.totalEvents,
		"delivered_events":   m.deliveredEvents,
		"failed_deliveries":  m.failedDeliveries,
		"subscriptions":      m.subscriptions,
		"active_subscribers": m.activeSubscribers,
		"events_by_type":     m.eventsByType,
	}
}

var (
	eventCounter uint64
	subCounter   uint64
	counterMu    sync.Mutex
)

func generateEventID() string {
	counterMu.Lock()
	defer counterMu.Unlock()
	eventCounter++
	return fmt.Sprintf("event-%d-%d", time.Now().UnixNano(), eventCounter)
}

func generateSubscriptionID() string {
	counterMu.Lock()
	defer counterMu.Unlock()
	subCounter++
	return fmt.Sprintf("sub-%d-%d", time.Now().UnixNano(), subCounter)
}

// StateChangeEvent represents a state change in the consensus
type StateChangeEvent struct {
	Component string `json:"component"`
	OldState  any    `json:"old_state"`
	NewState  any    `json:"new_state"`
	Reason    string `json:"reason,omitempty"`
}
