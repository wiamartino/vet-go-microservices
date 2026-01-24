package application

import (
	"errors"
	"time"

	"github.com/vet-go/client-service/domain"
)

// PetService handles business logic for pets
type PetService struct {
	repo       domain.PetRepository
	clientRepo domain.ClientRepository
}

// NewPetService creates a new pet service
func NewPetService(repo domain.PetRepository, clientRepo domain.ClientRepository) *PetService {
	return &PetService{
		repo:       repo,
		clientRepo: clientRepo,
	}
}

// FindAll returns all pets
func (s *PetService) FindAll() ([]domain.Pet, error) {
	return s.repo.FindAll()
}

// FindByID returns a pet by ID
func (s *PetService) FindByID(id uint) (domain.Pet, error) {
	if id == 0 {
		return domain.Pet{}, errors.New("invalid pet ID")
	}
	return s.repo.FindByID(id)
}

// FindByClientID returns all pets for a client
func (s *PetService) FindByClientID(clientID uint) ([]domain.Pet, error) {
	if clientID == 0 {
		return nil, errors.New("invalid client ID")
	}
	return s.repo.FindByClientID(clientID)
}

// Create creates a new pet
func (s *PetService) Create(pet *domain.Pet) error {
	// Validate
	if pet.Name == "" {
		return errors.New("pet name is required")
	}
	if pet.ClientID == 0 {
		return errors.New("client ID is required")
	}

	// Verify client exists
	if _, err := s.clientRepo.FindByID(pet.ClientID); err != nil {
		return errors.New("client not found")
	}

	pet.CreatedAt = time.Now()
	pet.UpdatedAt = time.Now()

	return s.repo.Create(pet)
}

// Update updates a pet
func (s *PetService) Update(pet *domain.Pet) error {
	if pet.PetID == 0 {
		return errors.New("invalid pet ID")
	}

	// Check if pet exists
	if _, err := s.repo.FindByID(pet.PetID); err != nil {
		return errors.New("pet not found")
	}

	pet.UpdatedAt = time.Now()
	return s.repo.Update(pet)
}

// Delete deletes a pet
func (s *PetService) Delete(id uint) error {
	if id == 0 {
		return errors.New("invalid pet ID")
	}

	// Check if pet exists
	if _, err := s.repo.FindByID(id); err != nil {
		return errors.New("pet not found")
	}

	return s.repo.Delete(id)
}
