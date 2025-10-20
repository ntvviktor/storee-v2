package application

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/domain/model/identity"
)

type OutboxProcessor struct {
	outboxRepository     identity.OutboxRepository
	userSearchRepository identity.UserSearchRepository
	pollInterval         time.Duration
	batchSize            int
	stopChan             chan struct{}
}

func NewOutboxProcessor(
	outboxRepository identity.OutboxRepository,
	userSearchRepository identity.UserSearchRepository,
	pollInterval time.Duration,
	batchSize int,
) *OutboxProcessor {
	return &OutboxProcessor{
		outboxRepository:     outboxRepository,
		userSearchRepository: userSearchRepository,
		pollInterval:         pollInterval,
		batchSize:            batchSize,
		stopChan:             make(chan struct{}),
	}
}

func (op *OutboxProcessor) Start(ctx context.Context) {
	log.Info("starting outbox processor...")

	ticker := time.NewTicker(op.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := op.processEvents(ctx); err != nil {
				log.Errorf("error processing outbox events: %v", err)
			}
		case <-op.stopChan:
			log.Info("stopping outbox processor...")
			return
		case <-ctx.Done():
			log.Info("context cancelled, stopping outbox processor...")
			return
		}
	}
}

func (op *OutboxProcessor) Stop() {
	close(op.stopChan)
}

func (op *OutboxProcessor) processEvents(ctx context.Context) error {
	events, err := op.outboxRepository.GetUnprocessedEvents(ctx, op.batchSize)
	if err != nil {
		return fmt.Errorf("failed to get unprocessed events: %w", err)
	}

	if len(events) == 0 {
		return nil
	}

	log.Infof("processing %d outbox events", len(events))

	for _, event := range events {
		if err := op.processEvent(ctx, event); err != nil {
			log.Errorf("failed to process event %s: %v", event.ID, err)
			if markErr := op.outboxRepository.MarkAsFailed(ctx, event.ID, err.Error()); markErr != nil {
				log.Errorf("failed to mark event as failed: %v", markErr)
			}
			continue
		}

		if err := op.outboxRepository.MarkAsProcessed(ctx, event.ID); err != nil {
			log.Errorf("failed to mark event as processed: %v", err)
		}
	}

	return nil
}

func (op *OutboxProcessor) processEvent(ctx context.Context, event *identity.OutboxEvent) error {
	switch event.EventType {
	case "UserCreated":
		return op.handleUserCreatedEvent(ctx, event)
	default:
		log.Warnf("unknown event type: %s", event.EventType)
		return nil
	}
}

func (op *OutboxProcessor) handleUserCreatedEvent(ctx context.Context, event *identity.OutboxEvent) error {
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(event.Payload), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal event payload: %w", err)
	}

	userID, ok := payload["user_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user_id in payload")
	}

	username, _ := payload["username"].(string)
	email, _ := payload["email"].(string)
	firstName, _ := payload["first_name"].(string)
	lastName, _ := payload["last_name"].(string)
	phoneNumber, _ := payload["phone_number"].(string)
	enabled, _ := payload["enabled"].(bool)

	user := &identity.User{
		Username: username,
		UserInfo: identity.UserInfo{
			Email: email,
			Name: identity.FullName{
				FirstName: firstName,
				LastName:  lastName,
			},
			PhoneNumber: phoneNumber,
		},
		Managed: identity.NewManaged(enabled, nil, nil),
	}

	if err := op.userSearchRepository.IndexUser(ctx, userID, user); err != nil {
		return fmt.Errorf("failed to index user in Elasticsearch: %w", err)
	}

	log.Infof("successfully synced user to Elasticsearch: user_id=%s, username=%s", userID, username)
	return nil
}
