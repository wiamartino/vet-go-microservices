package application

import (
	"errors"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/vet-go/appointment-service/domain"
	"github.com/vet-go/shared/events"
)

type AppointmentService struct {
	repo    domain.AppointmentRepository
	vetRepo domain.VeterinarianRepository
	pets    PetChecker
	now     func() time.Time
}

func NewAppointmentService(repo domain.AppointmentRepository, vetRepo domain.VeterinarianRepository, pets PetChecker) *AppointmentService {
	return &AppointmentService{repo: repo, vetRepo: vetRepo, pets: pets, now: time.Now}
}

func (s *AppointmentService) FindAll() ([]domain.Appointment, error) {
	return s.repo.FindAll()
}

func (s *AppointmentService) FindByID(id uint) (domain.Appointment, error) {
	appointment, err := s.repo.FindByID(id)
	return appointment, mapNotFound(err, "appointment")
}

func (s *AppointmentService) FindByPetID(petID uint) ([]domain.Appointment, error) {
	return s.repo.FindByPetID(petID)
}

func (s *AppointmentService) FindByClientID(clientID uint) ([]domain.Appointment, error) {
	return s.repo.FindByClientID(clientID)
}

func (s *AppointmentService) FindByVeterinarianID(vetID uint) ([]domain.Appointment, error) {
	if _, err := s.vetRepo.FindByID(vetID); err != nil {
		return nil, mapNotFound(err, "veterinarian")
	}
	return s.repo.FindByVeterinarianID(vetID)
}

func (s *AppointmentService) FindByDateRange(start, end time.Time) ([]domain.Appointment, error) {
	if start.After(end) {
		return nil, badRequest("start must not be after end")
	}
	return s.repo.FindByDateRange(start, end)
}

func (s *AppointmentService) FindByStatus(status domain.AppointmentStatus) ([]domain.Appointment, error) {
	if !domain.ValidStatuses[status] {
		return nil, badRequest("invalid appointment status")
	}
	return s.repo.FindByStatus(status)
}

// checkVet requires an existing, active veterinarian.
func (s *AppointmentService) checkVet(vetID uint) error {
	vet, err := s.vetRepo.FindByID(vetID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return badRequest("veterinarian not found")
		}
		return err
	}
	if !vet.IsActive {
		return badRequest("veterinarian is not active")
	}
	return nil
}

func (s *AppointmentService) Create(appointment *domain.Appointment, authHeader string) error {
	if !appointment.AppointmentDate.After(s.now()) {
		return badRequest("appointment date must be in the future")
	}
	if appointment.Status == "" {
		appointment.Status = domain.StatusScheduled
	}
	if appointment.Status != domain.StatusScheduled && appointment.Status != domain.StatusConfirmed {
		return badRequest("a new appointment must be scheduled or confirmed")
	}
	if err := s.checkVet(appointment.VeterinarianID); err != nil {
		return err
	}
	if err := s.pets.CheckPetOwner(appointment.PetID, appointment.ClientID, authHeader); err != nil {
		return err
	}
	appointment.ID = 0
	if err := s.repo.Create(appointment); err != nil {
		return err
	}
	return s.reload(appointment)
}

// Update replaces an open appointment. Finished appointments (completed,
// cancelled, no-show) are kept as history and can't be changed.
func (s *AppointmentService) Update(appointment *domain.Appointment, authHeader string) error {
	existing, err := s.repo.FindByID(appointment.ID)
	if err != nil {
		return mapNotFound(err, "appointment")
	}
	if existing.Status.IsFinal() {
		return conflict("cannot update an appointment that is " + string(existing.Status))
	}
	if appointment.Status == "" {
		appointment.Status = existing.Status
	}
	if !appointment.AppointmentDate.Equal(existing.AppointmentDate) && !appointment.AppointmentDate.After(s.now()) {
		return badRequest("appointment date must be in the future")
	}
	if appointment.VeterinarianID != existing.VeterinarianID {
		if err := s.checkVet(appointment.VeterinarianID); err != nil {
			return err
		}
	}
	if appointment.PetID != existing.PetID || appointment.ClientID != existing.ClientID {
		if err := s.pets.CheckPetOwner(appointment.PetID, appointment.ClientID, authHeader); err != nil {
			return err
		}
	}
	appointment.CreatedAt = existing.CreatedAt
	if err := s.repo.Update(appointment); err != nil {
		return err
	}
	return s.reload(appointment)
}

// UpdateStatus moves an open appointment to a new status.
func (s *AppointmentService) UpdateStatus(id uint, status domain.AppointmentStatus) (domain.Appointment, error) {
	if !domain.ValidStatuses[status] {
		return domain.Appointment{}, badRequest("invalid appointment status")
	}
	appointment, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Appointment{}, mapNotFound(err, "appointment")
	}
	if appointment.Status.IsFinal() {
		return domain.Appointment{}, conflict("cannot change the status of an appointment that is " + string(appointment.Status))
	}
	appointment.Status = status
	if err := s.repo.Update(&appointment); err != nil {
		return domain.Appointment{}, err
	}
	return appointment, nil
}

func (s *AppointmentService) Delete(id uint) error {
	if _, err := s.repo.FindByID(id); err != nil {
		return mapNotFound(err, "appointment")
	}
	return s.repo.Delete(id)
}

// reload refreshes appointment from the store so responses include the
// veterinarian and server-set fields.
func (s *AppointmentService) reload(appointment *domain.Appointment) error {
	fresh, err := s.repo.FindByID(appointment.ID)
	if err != nil {
		return err
	}
	*appointment = fresh
	return nil
}

// HandlePetDeleted deletes the appointments of a pet that client-service
// deleted. It is idempotent: a repeated event finds nothing to delete.
func (s *AppointmentService) HandlePetDeleted(event events.Event) error {
	n, err := s.repo.DeleteByPetID(event.PetID)
	if err != nil {
		return err
	}
	logrus.WithFields(logrus.Fields{"pet_id": event.PetID, "appointments": n}).Info("Deleted appointments of deleted pet")
	return nil
}
