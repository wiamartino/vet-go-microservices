package application

import (
	"errors"

	"github.com/vet-go/appointment-service/domain"
)

type VeterinarianService struct {
	repo domain.VeterinarianRepository
}

func NewVeterinarianService(repo domain.VeterinarianRepository) *VeterinarianService {
	return &VeterinarianService{repo: repo}
}

func (s *VeterinarianService) FindAll() ([]domain.Veterinarian, error) {
	return s.repo.FindAll()
}

func (s *VeterinarianService) FindByID(id uint) (domain.Veterinarian, error) {
	if id == 0 {
		return domain.Veterinarian{}, errors.New("invalid veterinarian ID")
	}
	return s.repo.FindByID(id)
}

func (s *VeterinarianService) FindActive() ([]domain.Veterinarian, error) {
	return s.repo.FindActive()
}

func (s *VeterinarianService) FindBySpecialty(specialty string) ([]domain.Veterinarian, error) {
	if specialty == "" {
		return nil, errors.New("specialty is required")
	}
	return s.repo.FindBySpecialty(specialty)
}

func (s *VeterinarianService) Create(vet *domain.Veterinarian) error {
	// Validation
	if vet.Name == "" {
		return errors.New("name is required")
	}
	if vet.Email == "" {
		return errors.New("email is required")
	}
	if vet.LicenseNumber == "" {
		return errors.New("license number is required")
	}

	return s.repo.Create(vet)
}

func (s *VeterinarianService) Update(vet *domain.Veterinarian) error {
	// Validation
	if vet.ID == 0 {
		return errors.New("invalid veterinarian ID")
	}
	if vet.Name == "" {
		return errors.New("name is required")
	}
	if vet.Email == "" {
		return errors.New("email is required")
	}
	if vet.LicenseNumber == "" {
		return errors.New("license number is required")
	}

	// Check if exists
	_, err := s.repo.FindByID(vet.ID)
	if err != nil {
		return errors.New("veterinarian not found")
	}

	return s.repo.Update(vet)
}

func (s *VeterinarianService) Delete(id uint) error {
	if id == 0 {
		return errors.New("invalid veterinarian ID")
	}

	// Check if exists
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("veterinarian not found")
	}

	return s.repo.Delete(id)
}
