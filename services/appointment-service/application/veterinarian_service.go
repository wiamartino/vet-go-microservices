package application

import (
	"errors"
	"strings"

	"github.com/vet-go/appointment-service/domain"
)

type VeterinarianService struct {
	repo            domain.VeterinarianRepository
	appointmentRepo domain.AppointmentRepository
}

func NewVeterinarianService(repo domain.VeterinarianRepository, appointmentRepo domain.AppointmentRepository) *VeterinarianService {
	return &VeterinarianService{repo: repo, appointmentRepo: appointmentRepo}
}

func (s *VeterinarianService) FindAll() ([]domain.Veterinarian, error) {
	return s.repo.FindAll()
}

func (s *VeterinarianService) FindByID(id uint) (domain.Veterinarian, error) {
	vet, err := s.repo.FindByID(id)
	return vet, mapNotFound(err, "veterinarian")
}

func (s *VeterinarianService) FindActive() ([]domain.Veterinarian, error) {
	return s.repo.FindActive()
}

func (s *VeterinarianService) FindBySpecialty(specialty string) ([]domain.Veterinarian, error) {
	if strings.TrimSpace(specialty) == "" {
		return nil, badRequest("specialty is required")
	}
	return s.repo.FindBySpecialty(specialty)
}

// checkUnique returns a 409 if another veterinarian already uses this
// email or license number.
func (s *VeterinarianService) checkUnique(vet *domain.Veterinarian) error {
	other, err := s.repo.FindConflicting(vet.Email, vet.LicenseNumber, vet.ID)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return nil
	case err != nil:
		return err
	case other.Email == vet.Email:
		return conflict("a veterinarian with this email already exists")
	default:
		return conflict("a veterinarian with this license number already exists")
	}
}

func (s *VeterinarianService) Create(vet *domain.Veterinarian) error {
	vet.ID = 0
	vet.Appointments = nil
	if err := s.checkUnique(vet); err != nil {
		return err
	}
	return s.repo.Create(vet)
}

func (s *VeterinarianService) Update(vet *domain.Veterinarian) error {
	existing, err := s.repo.FindByID(vet.ID)
	if err != nil {
		return mapNotFound(err, "veterinarian")
	}
	if err := s.checkUnique(vet); err != nil {
		return err
	}
	vet.Appointments = nil
	vet.CreatedAt = existing.CreatedAt
	return s.repo.Update(vet)
}

// Delete removes a veterinarian who has no appointments. One with
// appointments should be deactivated instead, keeping the history.
func (s *VeterinarianService) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return mapNotFound(err, "veterinarian")
	}
	appointments, err := s.appointmentRepo.FindByVeterinarianID(id)
	if err != nil {
		return err
	}
	if len(appointments) > 0 {
		return conflict("veterinarian has appointments; deactivate them instead (is_active=false)")
	}
	return s.repo.Delete(id)
}
