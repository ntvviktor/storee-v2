package persistence

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/domain/model/identity"
	"storee.com/e-commerce/internal/pkg/database"
)

type OutboxRepository struct {
	tableName string
	db        database.Database
}

func NewOutboxRepository(tableName string, db database.Database) identity.OutboxRepository {
	return &OutboxRepository{
		tableName: tableName,
		db:        db,
	}
}

func (or *OutboxRepository) SaveEvent(ctx context.Context, tx *sql.Tx, event identity.DomainEvent) error {
	eventID := uuid.New().String()

	query := fmt.Sprintf(`
		INSERT INTO %s (
			event_id, event_type, aggregate_id, payload, occurred_at, processed, created_at
		) VALUES (?, ?, ?, ?, ?, ?, NOW())
	`, or.tableName)

	_, err := tx.ExecContext(
		ctx,
		query,
		eventID,
		event.EventType(),
		event.AggregateID(),
		event.Payload(),
		event.OccurredAt(),
		false,
	)

	if err != nil {
		log.Errorf("failed to save event to outbox: %v", err)
		return fmt.Errorf("failed to save event to outbox: %w", err)
	}

	log.Infof("saved event to outbox: event_id=%s, event_type=%s, aggregate_id=%s",
		eventID, event.EventType(), event.AggregateID())

	return nil
}

func (or *OutboxRepository) GetUnprocessedEvents(ctx context.Context, limit int) ([]*identity.OutboxEvent, error) {
	query := fmt.Sprintf(`
		SELECT event_id, event_type, aggregate_id, payload, occurred_at, processed
		FROM %s
		WHERE processed = false
		ORDER BY created_at ASC
		LIMIT ?
	`, or.tableName)

	rows, err := or.db.QueryContext(ctx, query, limit)
	if err != nil {
		log.Errorf("failed to get unprocessed events: %v", err)
		return nil, fmt.Errorf("failed to get unprocessed events: %w", err)
	}
	defer rows.Close()

	var events []*identity.OutboxEvent
	for rows.Next() {
		var event identity.OutboxEvent
		err := rows.Scan(
			&event.ID,
			&event.EventType,
			&event.AggregateID,
			&event.Payload,
			&event.OccurredAt,
			&event.Processed,
		)
		if err != nil {
			log.Errorf("failed to scan event: %v", err)
			continue
		}
		events = append(events, &event)
	}

	if err = rows.Err(); err != nil {
		log.Errorf("error iterating events: %v", err)
		return nil, fmt.Errorf("error iterating events: %w", err)
	}

	log.Infof("retrieved %d unprocessed events from outbox", len(events))
	return events, nil
}

func (or *OutboxRepository) MarkAsProcessed(ctx context.Context, eventID string) error {
	query := fmt.Sprintf(`
		UPDATE %s
		SET processed = true, processed_at = NOW()
		WHERE event_id = ?
	`, or.tableName)

	result, err := or.db.ExecContext(ctx, query, eventID)
	if err != nil {
		log.Errorf("failed to mark event as processed: %v", err)
		return fmt.Errorf("failed to mark event as processed: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		log.Warnf("no event found with id: %s", eventID)
		return fmt.Errorf("no event found with id: %s", eventID)
	}

	log.Infof("marked event as processed: event_id=%s", eventID)
	return nil
}

func (or *OutboxRepository) MarkAsFailed(ctx context.Context, eventID string, errorMsg string) error {
	query := fmt.Sprintf(`
		UPDATE %s
		SET error_message = ?, failed_at = NOW()
		WHERE event_id = ?
	`, or.tableName)

	_, err := or.db.ExecContext(ctx, query, errorMsg, eventID)
	if err != nil {
		log.Errorf("failed to mark event as failed: %v", err)
		return fmt.Errorf("failed to mark event as failed: %w", err)
	}

	log.Warnf("marked event as failed: event_id=%s, error=%s", eventID, errorMsg)
	return nil
}
