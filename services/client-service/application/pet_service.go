package application

import (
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
	return &PetService{repo: repo, clientRepo: clientRepo}
}

// FindAll returns all pets
func (s *PetService) FindAll() ([]domain.Pet, error) {
	return s.repo.FindAll()
}

// FindByID returns a pet by ID
func (s *PetService) FindByID(id uint) (domain.Pet, error) {
	pet, err := s.repo.FindByID(id)
	return pet, mapNotFound(err, "pet")
}

// FindByClientID returns all pets for a client
func (s *PetService) FindByClientID(clientID uint) ([]domain.Pet, error) {
	if _, err := s.clientRepo.FindByID(clientID); err != nil {
		return nil, mapNotFound(err, "client")
	}
	return s.repo.FindByClientID(clientID)
}

// Create creates a new pet
func (s *PetService) Create(pet *domain.Pet) error {
	if _, err := s.clientRepo.FindByID(pet.ClientID); err != nil {
		return mapMissingRef(err, "client")
	}
	pet.PetID = 0
	pet.CreatedAt = time.Now()
	pet.UpdatedAt = pet.CreatedAt
	return s.repo.Create(pet)
}

// Update updates a pet
func (s *PetService) Update(pet *domain.Pet) error {
	existing, err := s.repo.FindByID(pet.PetID)
	if err != nil {
		return mapNotFound(err, "pet")
	}
	if pet.ClientID != existing.ClientID {
		if _, err := s.clientRepo.FindByID(pet.ClientID); err != nil {
			return mapMissingRef(err, "client")
		}
	}
	pet.CreatedAt = existing.CreatedAt
	pet.UpdatedAt = time.Now()
	return s.repo.Update(pet)
}

// Delete deletes a pet and its allergies.
func (s *PetService) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return mapNotFound(err, "pet")
	}
	return s.repo.Delete(id)
}
