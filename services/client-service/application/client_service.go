package application

import (
	"errors"
	"time"

	"github.com/vet-go/client-service/domain"
)

// ClientService handles business logic for clients
type ClientService struct {
	repo domain.ClientRepository
}

// NewClientService creates a new client service
func NewClientService(repo domain.ClientRepository) *ClientService {
	return &ClientService{repo: repo}
}

// FindAll returns all clients
func (s *ClientService) FindAll() ([]domain.Client, error) {
	return s.repo.FindAll()
}

// FindByID returns a client by ID
func (s *ClientService) FindByID(id uint) (domain.Client, error) {
	if id == 0 {
		return domain.Client{}, errors.New("invalid client ID")
	}
	return s.repo.FindByID(id)
}

// Create creates a new client
func (s *ClientService) Create(client *domain.Client) error {
	// Validate
	if client.FirstName == "" || client.LastName == "" {
		return errors.New("first name and last name are required")
	}
	if client.Email == "" {
		return errors.New("email is required")
	}

	// Check if email already exists
	if existing, err := s.repo.FindByEmail(client.Email); err == nil && existing.ClientID > 0 {
		return errors.New("email already exists")
	}

	client.CreatedAt = time.Now()
	client.UpdatedAt = time.Now()

	return s.repo.Create(client)
}

// Update updates a client
func (s *ClientService) Update(client *domain.Client) error {
	if client.ClientID == 0 {
		return errors.New("invalid client ID")
	}

	// Check if client exists
	if _, err := s.repo.FindByID(client.ClientID); err != nil {
		return errors.New("client not found")
	}

	client.UpdatedAt = time.Now()
	return s.repo.Update(client)
}

// Delete deletes a client
func (s *ClientService) Delete(id uint) error {
	if id == 0 {
		return errors.New("invalid client ID")
	}

	// Check if client exists
	if _, err := s.repo.FindByID(id); err != nil {
		return errors.New("client not found")
	}

	return s.repo.Delete(id)
}
