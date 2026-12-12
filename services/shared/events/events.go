// Package events defines the domain events services send each other and
// the handler that receives them.
//
// Events are delivered over HTTP, at least once: the publisher keeps
// retrying until the subscriber answers 2xx, so subscriber handlers must be
// idempotent. Publishers sign requests with a service token (role
// "service"); the endpoint is not exposed through the API gateway.
package events

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/shared/jwt"
	"github.com/vet-go/shared/response"
)

// Path is the endpoint, on every subscribing service, that receives events.
const Path = "/internal/events"

// RoleService is the role carried by tokens services use to call each other.
const RoleService = "service"

// Event types.
const (
	// PetDeleted is published by client-service after a pet is deleted.
	// Subscribers delete the data they hold for PetID.
	PetDeleted = "pet.deleted"
)

// Event is a fact one service tells the others about.
type Event struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	PetID      uint      `json:"pet_id,omitempty"`
}

// New returns an event of the given type with a fresh random ID.
func New(eventType string) Event {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return Event{ID: hex.EncodeToString(b), Type: eventType, OccurredAt: time.Now().UTC()}
}

// ServiceToken returns a short-lived token identifying the named service,
// signed with JWT_SECRET_KEY, for service-to-service calls.
func ServiceToken(service string) (string, error) {
	return jwt.GenerateTokenFor(0, service, RoleService, 5*time.Minute)
}

// HandlerFunc handles one event. Returning an error makes the publisher
// retry later, so it must be safe to run again.
type HandlerFunc func(Event) error

// Handler returns a Gin handler that decodes an event and runs the handler
// registered for its type. Events of other types are acknowledged and
// ignored, so a publisher never retries an event a subscriber doesn't need.
// Put it behind the auth middleware, restricted to RoleService.
func Handler(handlers map[string]HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		var event Event
		if err := c.ShouldBindJSON(&event); err != nil || event.ID == "" || event.Type == "" {
			response.RespondWithError(c, http.StatusBadRequest, "invalid event")
			return
		}
		if err := validate(event); err != nil {
			response.RespondWithError(c, http.StatusBadRequest, err.Error())
			return
		}

		log := logrus.WithFields(logrus.Fields{"event_id": event.ID, "event_type": event.Type})
		handle, ok := handlers[event.Type]
		if !ok {
			log.Debug("Ignoring event of unhandled type")
			c.Status(http.StatusNoContent)
			return
		}
		if err := handle(event); err != nil {
			log.WithError(err).Error("Failed to handle event; the publisher will retry")
			response.RespondWithError(c, http.StatusInternalServerError, "failed to handle event")
			return
		}
		log.Info("Handled event")
		c.Status(http.StatusNoContent)
	}
}

func validate(event Event) error {
	if event.Type == PetDeleted && event.PetID == 0 {
		return errors.New("pet.deleted event without pet_id")
	}
	return nil
}
