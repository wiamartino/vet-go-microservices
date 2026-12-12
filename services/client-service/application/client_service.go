package application

import (
	"errors"
	"strings"
	"time"

	"github.com/vet-go/client-service/domain"
)

// ClientService handles business logic for clients
type ClientService struct {
	repo    domain.ClientRepository
	petRepo domain.PetRepository
}

// NewClientService creates a new client service
func NewClientService(repo domain.ClientRepository, petRepo domain.PetRepository) *ClientService {
	return &ClientService{repo: repo, petRepo: petRepo}
}

// FindAll returns all clients
func (s *ClientService) FindAll() ([]domain.Client, error) {
	return s.repo.FindAll()
}

// FindByID returns a client by ID
func (s *ClientService) FindByID(id uint) (domain.Client, error) {
	client, err := s.repo.FindByID(id)
	return client, mapNotFound(err, "client")
}

// checkEmailFree returns a 409 if another client already uses email.
func (s *ClientService) checkEmailFree(email string, selfID uint) error {
	existing, err := s.repo.FindByEmail(email)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return nil
	case err != nil:
		return err
	case existing.ClientID != selfID:
		return conflict("email already exists")
	}
	return nil
}

// Create creates a new client
func (s *ClientService) Create(client *domain.Client) error {
	client.Email = strings.TrimSpace(client.Email)
	if err := s.checkEmailFree(client.Email, 0); err != nil {
		return err
	}
	client.ClientID = 0
	client.CreatedAt = time.Now()
	client.UpdatedAt = client.CreatedAt
	return s.repo.Create(client)
}

// Update updates a client
func (s *ClientService) Update(client *domain.Client) error {
	existing, err := s.repo.FindByID(client.ClientID)
	if err != nil {
		return mapNotFound(err, "client")
	}
	client.Email = strings.TrimSpace(client.Email)
	if err := s.checkEmailFree(client.Email, client.ClientID); err != nil {
		return err
	}
	client.CreatedAt = existing.CreatedAt
	client.UpdatedAt = time.Now()
	return s.repo.Update(client)
}

// Delete deletes a client. A client who still has pets can't be deleted:
// their pets would be orphaned.
func (s *ClientService) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return mapNotFound(err, "client")
	}
	pets, err := s.petRepo.FindByClientID(id)
	if err != nil {
		return err
	}
	if len(pets) > 0 {
		return conflict("client still has pets; delete or reassign them first")
	}
	return s.repo.Delete(id)
}
