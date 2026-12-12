package repositories

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vet-go/client-service/domain"
	"github.com/vet-go/client-service/infrastructure/database"
)

// OutboxRepository implements domain.OutboxRepository
type OutboxRepository struct {
	db *database.DB
}

// NewOutboxRepository creates a new outbox repository
func NewOutboxRepository(db *database.DB) *OutboxRepository {
	return &OutboxRepository{db: db}
}

// ProcessNext locks one due, undelivered message with SELECT ... FOR UPDATE
// SKIP LOCKED, so several instances of the service can dispatch at once
// without delivering the same message twice concurrently.
func (r *OutboxRepository) ProcessNext(deliver func(domain.OutboxMessage) error, retryAfter func(int) time.Duration) (bool, error) {
	processed := false
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var msg domain.OutboxMessage
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("delivered_at IS NULL AND next_attempt_at <= ?", time.Now()).
			Order("id").
			First(&msg).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		processed = true

		now := time.Now()
		if deliverErr := deliver(msg); deliverErr != nil {
			attempts := msg.Attempts + 1
			return tx.Model(&msg).Updates(map[string]interface{}{
				"attempts":        attempts,
				"last_error":      deliverErr.Error(),
				"next_attempt_at": now.Add(retryAfter(attempts)),
			}).Error
		}
		return tx.Model(&msg).Updates(map[string]interface{}{
			"attempts":     msg.Attempts + 1,
			"last_error":   "",
			"delivered_at": now,
		}).Error
	})
	return processed, err
}
