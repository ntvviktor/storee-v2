package identity

import "time"

type DomainEvent interface {
	EventType() string
	AggregateID() string
	OccurredAt() time.Time
	Payload() string
}

type UserCreatedEvent struct {
	eventType   string
	aggregateID string
	occurredAt  time.Time
	payload     string
}

func NewUserCreatedEvent(userID string, payload string) *UserCreatedEvent {
	return &UserCreatedEvent{
		eventType:   "UserCreated",
		aggregateID: userID,
		occurredAt:  time.Now(),
		payload:     payload,
	}
}

func (e *UserCreatedEvent) EventType() string {
	return e.eventType
}

func (e *UserCreatedEvent) AggregateID() string {
	return e.aggregateID
}

func (e *UserCreatedEvent) OccurredAt() time.Time {
	return e.occurredAt
}

func (e *UserCreatedEvent) Payload() string {
	return e.payload
}
