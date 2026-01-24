package application

import (
	"errors"
	"time"

	"github.com/vet-go/client-service/domain"
)

// AllergyService handles business logic for allergies
type AllergyService struct {
	repo    domain.AllergyRepository
	petRepo domain.PetRepository
}

// NewAllergyService creates a new allergy service
func NewAllergyService(repo domain.AllergyRepository, petRepo domain.PetRepository) *AllergyService {
	return &AllergyService{
		repo:    repo,
		petRepo: petRepo,
	}
}

// FindByPetID returns all allergies for a pet
func (s *AllergyService) FindByPetID(petID uint) ([]domain.Allergy, error) {
	if petID == 0 {
		return nil, errors.New("invalid pet ID")
	}

	// Verify pet exists
	if _, err := s.petRepo.FindByID(petID); err != nil {
		return nil, errors.New("pet not found")
	}

	return s.repo.FindByPetID(petID)
}

// FindActiveByPetID returns active allergies for a pet
func (s *AllergyService) FindActiveByPetID(petID uint) ([]domain.Allergy, error) {
	if petID == 0 {
		return nil, errors.New("invalid pet ID")
	}
	return s.repo.FindActiveByPetID(petID)
}

// Create creates a new allergy
func (s *AllergyService) Create(allergy *domain.Allergy) error {
	// Validate
	if allergy.PetID == 0 {
		return errors.New("pet ID is required")
	}
	if allergy.Allergen == "" {
		return errors.New("allergen is required")
	}

	// Verify pet exists
	if _, err := s.petRepo.FindByID(allergy.PetID); err != nil {
		return errors.New("pet not found")
	}

	allergy.CreatedAt = time.Now()
	allergy.UpdatedAt = time.Now()

	return s.repo.Create(allergy)
}

// Update updates an allergy
func (s *AllergyService) Update(allergy *domain.Allergy) error {
	if allergy.AllergyID == 0 {
		return errors.New("invalid allergy ID")
	}

	// Check if allergy exists
	if _, err := s.repo.FindByID(allergy.AllergyID); err != nil {
		return errors.New("allergy not found")
	}

	allergy.UpdatedAt = time.Now()
	return s.repo.Update(allergy)
}

// Delete deletes an allergy
func (s *AllergyService) Delete(id uint) error {
	if id == 0 {
		return errors.New("invalid allergy ID")
	}

	// Check if allergy exists
	if _, err := s.repo.FindByID(id); err != nil {
		return errors.New("allergy not found")
	}

	return s.repo.Delete(id)
}
