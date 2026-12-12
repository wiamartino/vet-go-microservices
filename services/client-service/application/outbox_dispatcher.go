package application

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/vet-go/client-service/domain"
	"github.com/vet-go/shared/events"
)

const (
	// dispatchInterval is how often the dispatcher looks for messages that
	// are due for a retry when nothing wakes it earlier.
	dispatchInterval = 5 * time.Second
	maxRetryDelay    = 5 * time.Minute
	// maxPerRound bounds one dispatch round, so a large backlog doesn't
	// starve the wake-up and shutdown checks.
	maxPerRound = 500
)

// EventPublisher turns an event into outbox messages and gets them sent.
type EventPublisher interface {
	// Messages returns one outbox message per subscriber, to be stored in
	// the same transaction as the change the event reports.
	Messages(event events.Event) ([]domain.OutboxMessage, error)
	// Notify asks for stored messages to be delivered now.
	Notify()
}

// OutboxDispatcher delivers outbox messages to subscribing services over
// HTTP, retrying with exponential back-off until each one answers 2xx.
type OutboxDispatcher struct {
	repo        domain.OutboxRepository
	subscribers map[string]string // subscriber name -> base URL
	client      *http.Client
	token       func() (string, error)
	wake        chan struct{}
}

// NewOutboxDispatcher creates a dispatcher for the given subscribers
// (service name -> base URL).
func NewOutboxDispatcher(repo domain.OutboxRepository, subscribers map[string]string) *OutboxDispatcher {
	return &OutboxDispatcher{
		repo:        repo,
		subscribers: subscribers,
		client:      &http.Client{Timeout: 5 * time.Second},
		token:       func() (string, error) { return events.ServiceToken("client-service") },
		wake:        make(chan struct{}, 1),
	}
}

// Messages implements EventPublisher.
func (d *OutboxDispatcher) Messages(event events.Event) ([]domain.OutboxMessage, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(d.subscribers))
	for name := range d.subscribers {
		names = append(names, name)
	}
	sort.Strings(names)

	now := time.Now()
	msgs := make([]domain.OutboxMessage, 0, len(names))
	for _, name := range names {
		msgs = append(msgs, domain.OutboxMessage{
			EventID:       event.ID,
			EventType:     event.Type,
			Payload:       string(payload),
			Subscriber:    name,
			NextAttemptAt: now,
		})
	}
	return msgs, nil
}

// Notify implements EventPublisher. It never blocks.
func (d *OutboxDispatcher) Notify() {
	select {
	case d.wake <- struct{}{}:
	default: // a wake-up is already pending
	}
}

// Run delivers messages until ctx is cancelled: whenever Notify is called,
// and every few seconds for retries and for messages left by a restart.
func (d *OutboxDispatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(dispatchInterval)
	defer ticker.Stop()
	for {
		if _, err := d.DispatchDue(); err != nil {
			logrus.WithError(err).Error("Outbox dispatch failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-d.wake:
		case <-ticker.C:
		}
	}
}

// DispatchDue tries every message that is due once, and returns how many
// it tried.
func (d *OutboxDispatcher) DispatchDue() (int, error) {
	n := 0
	for n < maxPerRound {
		processed, err := d.repo.ProcessNext(d.deliver, retryAfter)
		if err != nil || !processed {
			return n, err
		}
		n++
	}
	return n, nil
}

func (d *OutboxDispatcher) deliver(msg domain.OutboxMessage) error {
	log := logrus.WithFields(logrus.Fields{
		"event_id": msg.EventID, "event_type": msg.EventType,
		"subscriber": msg.Subscriber, "attempt": msg.Attempts + 1,
	})
	err := d.post(msg)
	if err != nil {
		log.WithError(err).Warn("Event delivery failed; will retry")
		return err
	}
	log.Info("Event delivered")
	return nil
}

func (d *OutboxDispatcher) post(msg domain.OutboxMessage) error {
	baseURL, ok := d.subscribers[msg.Subscriber]
	if !ok {
		return fmt.Errorf("no URL configured for subscriber %q", msg.Subscriber)
	}
	token, err := d.token()
	if err != nil {
		return fmt.Errorf("creating service token: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+events.Path, bytes.NewBufferString(msg.Payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("subscriber answered %d: %s", resp.StatusCode, bytes.TrimSpace(body))
	}
	return nil
}

// retryAfter is the back-off before attempt number attempts+1: 1s, 2s, 4s,
// ... up to 5 minutes.
func retryAfter(attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	if attempts > 20 { // far past the cap; avoids shifting too far
		return maxRetryDelay
	}
	d := time.Duration(1<<(attempts-1)) * time.Second
	if d > maxRetryDelay {
		return maxRetryDelay
	}
	return d
}
