package domain

import "time"

// OutboxMessage is an event waiting to be delivered to one subscriber. It
// is written in the same transaction as the change it reports, so an event
// is stored if and only if the change is committed, and is retried until
// the subscriber acknowledges it.
type OutboxMessage struct {
	ID            uint       `gorm:"primaryKey"`
	EventID       string     `gorm:"size:64;not null;index"`
	EventType     string     `gorm:"size:64;not null"`
	Payload       string     `gorm:"type:text;not null"` // the event, as JSON
	Subscriber    string     `gorm:"size:64;not null"`
	Attempts      int        `gorm:"not null;default:0"`
	NextAttemptAt time.Time  `gorm:"not null;index"`
	LastError     string     `gorm:"type:text"`
	DeliveredAt   *time.Time `gorm:"index"`
	CreatedAt     time.Time
}

// OutboxRepository gives the dispatcher access to undelivered messages.
type OutboxRepository interface {
	// ProcessNext locks the oldest undelivered message that is due, if any,
	// and passes it to deliver. A nil result marks it delivered; an error is
	// recorded and the message is retried after retryAfter(attempts).
	// It reports whether a message was processed.
	ProcessNext(deliver func(OutboxMessage) error, retryAfter func(attempts int) time.Duration) (bool, error)
}
