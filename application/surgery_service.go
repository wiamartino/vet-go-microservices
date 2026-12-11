package application

import (
	"errors"
	"go-vet/domain"
	"go-vet/utils"
	"time"
)

type SurgeryService struct {
	repo domain.SurgeryRepository
}

func NewSurgeryService(repo domain.SurgeryRepository) *SurgeryService {
	return &SurgeryService{repo: repo}
}

func (s *SurgeryService) GetAllSurgeries() ([]domain.Surgery, error) {
	return s.repo.FindAll()
}

func (s *SurgeryService) GetSurgeryByID(id uint) (domain.Surgery, error) {
	if id == 0 {
		return domain.Surgery{}, errors.New("invalid surgery ID")
	}
	return s.repo.FindByID(id)
}

func (s *SurgeryService) GetSurgeriesByPetID(petID uint) ([]domain.Surgery, error) {
	if petID == 0 {
		return nil, errors.New("invalid pet ID")
	}
	return s.repo.FindByPetID(petID)
}

func (s *SurgeryService) GetSurgeriesByStatus(status domain.SurgeryStatus) ([]domain.Surgery, error) {
	return s.repo.FindByStatus(status)
}

// GetScheduledSurgeries returns surgeries scheduled on any day from startDate
// through endDate, both inclusive. Only the calendar date of each argument is
// used, so a surgery at 15:00 on endDate is included.
func (s *SurgeryService) GetScheduledSurgeries(startDate, endDate time.Time) ([]domain.Surgery, error) {
	start := truncateToDay(startDate)
	end := truncateToDay(endDate)
	if start.After(end) {
		return nil, utils.NewBadRequestError("start date must not be after end date")
	}
	// The repository range is half-open [from, to): extend to the start of
	// the day after endDate so the whole end day is included.
	return s.repo.FindScheduledSurgeries(start, end.AddDate(0, 0, 1))
}

func truncateToDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func (s *SurgeryService) CreateSurgery(surgery *domain.Surgery) error {
	if surgery.PetID == 0 {
		return errors.New("pet ID is required")
	}
	if surgery.VeterinarianID == 0 {
		return errors.New("veterinarian ID is required")
	}
	if surgery.SurgeryName == "" {
		return errors.New("surgery name is required")
	}
	if surgery.ScheduledDate.IsZero() {
		return errors.New("scheduled date is required")
	}
	if surgery.Status == "" {
		surgery.Status = domain.SurgeryStatusScheduled
	}
	if surgery.SurgeryType == "" {
		surgery.SurgeryType = domain.SurgeryTypeRoutine
	}
	surgery.CreatedAt = time.Now()
	surgery.UpdatedAt = time.Now()
	return s.repo.Create(surgery)
}

func (s *SurgeryService) UpdateSurgery(surgery *domain.Surgery) error {
	if surgery.SurgeryID == 0 {
		return errors.New("surgery ID is required")
	}
	_, err := s.repo.FindByID(surgery.SurgeryID)
	if err != nil {
		return errors.New("surgery not found")
	}
	surgery.UpdatedAt = time.Now()
	return s.repo.Update(surgery)
}

func (s *SurgeryService) StartSurgery(id uint) error {
	surgery, err := s.repo.FindByID(id)
	if err != nil {
		return utils.NewNotFoundError("Surgery")
	}
	if surgery.Status != domain.SurgeryStatusScheduled {
		return utils.NewConflictError("surgery must be in scheduled status to start")
	}
	surgery.Status = domain.SurgeryStatusInProgress
	surgery.UpdatedAt = time.Now()
	return s.repo.Update(&surgery)
}

func (s *SurgeryService) CompleteSurgery(id uint, postOpNotes string, complications string) error {
	surgery, err := s.repo.FindByID(id)
	if err != nil {
		return utils.NewNotFoundError("Surgery")
	}
	// Only a scheduled or in-progress surgery can be completed; a cancelled
	// or already-completed one must not be (re)marked as performed.
	if surgery.Status != domain.SurgeryStatusScheduled && surgery.Status != domain.SurgeryStatusInProgress {
		return utils.NewConflictError("only scheduled or in-progress surgeries can be completed")
	}
	now := time.Now()
	surgery.Status = domain.SurgeryStatusCompleted
	surgery.ActualDate = &now
	surgery.PostOpNotes = postOpNotes
	surgery.Complications = complications
	surgery.UpdatedAt = now
	return s.repo.Update(&surgery)
}

func (s *SurgeryService) CancelSurgery(id uint) error {
	surgery, err := s.repo.FindByID(id)
	if err != nil {
		return utils.NewNotFoundError("Surgery")
	}
	if surgery.Status == domain.SurgeryStatusCompleted {
		return utils.NewConflictError("cannot cancel completed surgery")
	}
	if surgery.Status == domain.SurgeryStatusCancelled {
		return utils.NewConflictError("surgery is already cancelled")
	}
	surgery.Status = domain.SurgeryStatusCancelled
	surgery.UpdatedAt = time.Now()
	return s.repo.Update(&surgery)
}

func (s *SurgeryService) DeleteSurgery(id uint) error {
	if id == 0 {
		return errors.New("invalid surgery ID")
	}
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("surgery not found")
	}
	return s.repo.Delete(id)
}
