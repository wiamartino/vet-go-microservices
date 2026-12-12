package application

import (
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
	return &AllergyService{repo: repo, petRepo: petRepo}
}

// FindAll returns all allergies
func (s *AllergyService) FindAll() ([]domain.Allergy, error) {
	return s.repo.FindAll()
}

// FindByID returns one allergy
func (s *AllergyService) FindByID(id uint) (domain.Allergy, error) {
	allergy, err := s.repo.FindByID(id)
	return allergy, mapNotFound(err, "allergy")
}

// FindBySeverity returns allergies of one severity
func (s *AllergyService) FindBySeverity(severity domain.AllergySeverity) ([]domain.Allergy, error) {
	if !domain.ValidAllergySeverities[severity] {
		return nil, badRequest("severity must be one of mild, moderate, severe, fatal")
	}
	return s.repo.FindBySeverity(severity)
}

// FindByPetID returns all allergies for a pet
func (s *AllergyService) FindByPetID(petID uint) ([]domain.Allergy, error) {
	if _, err := s.petRepo.FindByID(petID); err != nil {
		return nil, mapNotFound(err, "pet")
	}
	return s.repo.FindByPetID(petID)
}

// FindActiveByPetID returns active allergies for a pet
func (s *AllergyService) FindActiveByPetID(petID uint) ([]domain.Allergy, error) {
	if _, err := s.petRepo.FindByID(petID); err != nil {
		return nil, mapNotFound(err, "pet")
	}
	return s.repo.FindActiveByPetID(petID)
}

func validateAllergy(allergy *domain.Allergy) error {
	if !domain.ValidAllergyTypes[allergy.AllergyType] {
		return badRequest("allergy_type must be one of food, medication, environment, insect, other")
	}
	if !domain.ValidAllergySeverities[allergy.Severity] {
		return badRequest("severity must be one of mild, moderate, severe, fatal")
	}
	return nil
}

// Create creates a new allergy
func (s *AllergyService) Create(allergy *domain.Allergy) error {
	if err := validateAllergy(allergy); err != nil {
		return err
	}
	if _, err := s.petRepo.FindByID(allergy.PetID); err != nil {
		return mapMissingRef(err, "pet")
	}
	allergy.AllergyID = 0
	allergy.CreatedAt = time.Now()
	allergy.UpdatedAt = allergy.CreatedAt
	return s.repo.Create(allergy)
}

// Update updates an allergy
func (s *AllergyService) Update(allergy *domain.Allergy) error {
	if err := validateAllergy(allergy); err != nil {
		return err
	}
	existing, err := s.repo.FindByID(allergy.AllergyID)
	if err != nil {
		return mapNotFound(err, "allergy")
	}
	if allergy.PetID != existing.PetID {
		if _, err := s.petRepo.FindByID(allergy.PetID); err != nil {
			return mapMissingRef(err, "pet")
		}
	}
	allergy.CreatedAt = existing.CreatedAt
	allergy.UpdatedAt = time.Now()
	return s.repo.Update(allergy)
}

// SetActive marks an allergy active or inactive (resolved).
func (s *AllergyService) SetActive(id uint, active bool) (domain.Allergy, error) {
	allergy, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Allergy{}, mapNotFound(err, "allergy")
	}
	allergy.IsActive = active
	allergy.UpdatedAt = time.Now()
	if err := s.repo.Update(&allergy); err != nil {
		return domain.Allergy{}, err
	}
	return allergy, nil
}

// Delete deletes an allergy
func (s *AllergyService) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return mapNotFound(err, "allergy")
	}
	return s.repo.Delete(id)
}
