package identity

import (
	"context"
	"database/sql"
)

type OutboxEvent struct {
	ID          string
	EventType   string
	AggregateID string
	Payload     string
	OccurredAt  string
	Processed   bool
}

type OutboxRepository interface {
	SaveEvent(ctx context.Context, tx *sql.Tx, event DomainEvent) error
	GetUnprocessedEvents(ctx context.Context, limit int) ([]*OutboxEvent, error)
	MarkAsProcessed(ctx context.Context, eventID string) error
	MarkAsFailed(ctx context.Context, eventID string, errorMsg string) error
}
