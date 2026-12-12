package domain

import "time"

// Pet represents a pet belonging to a client
type Pet struct {
	PetID       uint      `gorm:"primaryKey" json:"pet_id"`
	Name        string    `json:"name" binding:"required,min=1,max=100"`
	Species     string    `json:"species" binding:"required"`
	Breed       string    `json:"breed"`
	DateOfBirth time.Time `json:"date_of_birth"`
	ClientID    uint      `json:"client_id" binding:"required"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PetRepository defines the interface for pet data access
type PetRepository interface {
	FindAll() ([]Pet, error)
	FindByID(id uint) (Pet, error)
	FindByClientID(clientID uint) ([]Pet, error)
	Create(pet *Pet) error
	Update(pet *Pet) error
	// Delete deletes the pet and its allergies, and stores outbox in the
	// same transaction.
	Delete(id uint, outbox []OutboxMessage) error
}
