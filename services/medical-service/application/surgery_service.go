package application

import (
	"time"

	"github.com/vet-go/medical-service/domain"
)

// SurgeryService handles surgery business logic.
//
// A surgery moves scheduled -> in_progress -> completed, and can be
// cancelled until it is completed. Its status changes only through Start,
// Complete and Cancel, never through Update.
type SurgeryService struct {
	repo    domain.SurgeryRepository
	records domain.MedicalRecordRepository
	refs    References
	now     func() time.Time
}

func NewSurgeryService(repo domain.SurgeryRepository, records domain.MedicalRecordRepository, refs References) *SurgeryService {
	return &SurgeryService{repo: repo, records: records, refs: refs, now: time.Now}
}

func (s *SurgeryService) FindAll() ([]domain.Surgery, error) {
	return s.repo.FindAll()
}

func (s *SurgeryService) FindByID(id uint) (domain.Surgery, error) {
	surgery, err := s.repo.FindByID(id)
	return surgery, mapNotFound(err, "surgery")
}

func (s *SurgeryService) FindByPetID(petID uint) ([]domain.Surgery, error) {
	return s.repo.FindByPetID(petID)
}

func (s *SurgeryService) FindByStatus(status domain.SurgeryStatus) ([]domain.Surgery, error) {
	if !domain.ValidSurgeryStatuses[status] {
		return nil, badRequest("invalid surgery status")
	}
	return s.repo.FindByStatus(status)
}

// FindScheduled returns surgeries scheduled on any day from startDate
// through endDate, both inclusive. Only the calendar date of each argument
// is used, so a surgery at 15:00 on endDate is included.
func (s *SurgeryService) FindScheduled(startDate, endDate time.Time) ([]domain.Surgery, error) {
	start, end := truncateToDay(startDate), truncateToDay(endDate)
	if start.After(end) {
		return nil, badRequest("start_date must not be after end_date")
	}
	return s.repo.FindScheduledBetween(start, end.AddDate(0, 0, 1))
}

func truncateToDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func validateSurgeryType(surgery *domain.Surgery) error {
	if surgery.Type == "" {
		surgery.Type = domain.SurgeryTypeOther
	}
	if !domain.ValidSurgeryTypes[surgery.Type] {
		return badRequest("invalid surgery type")
	}
	return nil
}

func (s *SurgeryService) Create(surgery *domain.Surgery, authHeader string) error {
	if err := validateSurgeryType(surgery); err != nil {
		return err
	}
	if err := s.refs.CheckPet(surgery.PetID, authHeader); err != nil {
		return err
	}
	if err := s.refs.CheckVeterinarian(surgery.VeterinarianID, authHeader); err != nil {
		return err
	}
	if err := requireOptionalRecord(s.records, surgery.MedicalRecordID); err != nil {
		return err
	}
	surgery.ID = 0
	surgery.Status = domain.SurgeryStatusScheduled
	surgery.ActualDate = nil
	return s.repo.Create(surgery)
}

// Update replaces the editable fields. Status and the actual date are
// kept: they are set by the workflow methods.
func (s *SurgeryService) Update(surgery *domain.Surgery, authHeader string) error {
	if err := validateSurgeryType(surgery); err != nil {
		return err
	}
	existing, err := s.repo.FindByID(surgery.ID)
	if err != nil {
		return mapNotFound(err, "surgery")
	}
	if surgery.PetID != existing.PetID {
		if err := s.refs.CheckPet(surgery.PetID, authHeader); err != nil {
			return err
		}
	}
	if surgery.VeterinarianID != existing.VeterinarianID {
		if err := s.refs.CheckVeterinarian(surgery.VeterinarianID, authHeader); err != nil {
			return err
		}
	}
	if !sameID(surgery.MedicalRecordID, existing.MedicalRecordID) {
		if err := requireOptionalRecord(s.records, surgery.MedicalRecordID); err != nil {
			return err
		}
	}
	surgery.Status = existing.Status
	surgery.ActualDate = existing.ActualDate
	surgery.CreatedAt = existing.CreatedAt
	return s.repo.Update(surgery)
}

// transition loads a surgery, checks that its current status allows the
// change, applies it and saves.
func (s *SurgeryService) transition(id uint, allowed []domain.SurgeryStatus, refusal string, apply func(*domain.Surgery)) (domain.Surgery, error) {
	surgery, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Surgery{}, mapNotFound(err, "surgery")
	}
	ok := false
	for _, st := range allowed {
		ok = ok || surgery.Status == st
	}
	if !ok {
		return domain.Surgery{}, conflict(refusal)
	}
	apply(&surgery)
	if err := s.repo.Update(&surgery); err != nil {
		return domain.Surgery{}, err
	}
	return surgery, nil
}

func (s *SurgeryService) Start(id uint) (domain.Surgery, error) {
	return s.transition(id,
		[]domain.SurgeryStatus{domain.SurgeryStatusScheduled},
		"only scheduled surgeries can be started",
		func(sg *domain.Surgery) { sg.Status = domain.SurgeryStatusInProgress })
}

func (s *SurgeryService) Complete(id uint, postOpCare, complications string) (domain.Surgery, error) {
	return s.transition(id,
		[]domain.SurgeryStatus{domain.SurgeryStatusScheduled, domain.SurgeryStatusInProgress},
		"only scheduled or in-progress surgeries can be completed",
		func(sg *domain.Surgery) {
			now := s.now()
			sg.Status = domain.SurgeryStatusCompleted
			sg.ActualDate = &now
			if postOpCare != "" {
				sg.PostOpCare = postOpCare
			}
			if complications != "" {
				sg.Complications = complications
			}
		})
}

func (s *SurgeryService) Cancel(id uint) (domain.Surgery, error) {
	return s.transition(id,
		[]domain.SurgeryStatus{domain.SurgeryStatusScheduled, domain.SurgeryStatusInProgress},
		"only scheduled or in-progress surgeries can be cancelled",
		func(sg *domain.Surgery) { sg.Status = domain.SurgeryStatusCancelled })
}

func (s *SurgeryService) Delete(id uint) error {
	return mapNotFound(s.repo.Delete(id), "surgery")
}
