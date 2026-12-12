package application

import (
	"time"

	"github.com/vet-go/medical-service/domain"
)

// VaccinationService handles vaccination business logic.
//
// A vaccination starts as scheduled. Completing it records the vet, the
// date given and any side effects; cancelling it takes it off the due
// lists. Its status changes only through Complete and Cancel, never
// through Update.
type VaccinationService struct {
	repo    domain.VaccinationRepository
	records domain.MedicalRecordRepository
	refs    References
	now     func() time.Time
}

func NewVaccinationService(repo domain.VaccinationRepository, records domain.MedicalRecordRepository, refs References) *VaccinationService {
	return &VaccinationService{repo: repo, records: records, refs: refs, now: time.Now}
}

func (s *VaccinationService) FindAll() ([]domain.Vaccination, error) {
	return s.repo.FindAll()
}

func (s *VaccinationService) FindByID(id uint) (domain.Vaccination, error) {
	vaccination, err := s.repo.FindByID(id)
	return vaccination, mapNotFound(err, "vaccination")
}

func (s *VaccinationService) FindByPetID(petID uint) ([]domain.Vaccination, error) {
	return s.repo.FindByPetID(petID)
}

// FindDue returns scheduled vaccinations due within the next daysAhead
// days, overdue ones included.
func (s *VaccinationService) FindDue(daysAhead int) ([]domain.Vaccination, error) {
	if daysAhead < 0 {
		return nil, badRequest("days must not be negative")
	}
	return s.repo.FindScheduledDueBefore(s.now().AddDate(0, 0, daysAhead))
}

// FindOverdue returns scheduled vaccinations whose due date has passed.
func (s *VaccinationService) FindOverdue() ([]domain.Vaccination, error) {
	return s.repo.FindScheduledDueBefore(s.now())
}

func (s *VaccinationService) Create(v *domain.Vaccination, authHeader string) error {
	if err := s.refs.CheckPet(v.PetID, authHeader); err != nil {
		return err
	}
	if v.VeterinarianID != nil {
		if err := s.refs.CheckVeterinarian(*v.VeterinarianID, authHeader); err != nil {
			return err
		}
	}
	if err := requireOptionalRecord(s.records, v.MedicalRecordID); err != nil {
		return err
	}
	v.ID = 0
	v.Status = domain.VaccinationStatusScheduled
	return s.repo.Create(v)
}

// Update replaces the editable fields. Status, the administration date and
// side effects are kept: they are set by Complete.
func (s *VaccinationService) Update(v *domain.Vaccination, authHeader string) error {
	existing, err := s.repo.FindByID(v.ID)
	if err != nil {
		return mapNotFound(err, "vaccination")
	}
	if v.PetID != existing.PetID {
		if err := s.refs.CheckPet(v.PetID, authHeader); err != nil {
			return err
		}
	}
	if v.VeterinarianID != nil && !sameID(v.VeterinarianID, existing.VeterinarianID) {
		if err := s.refs.CheckVeterinarian(*v.VeterinarianID, authHeader); err != nil {
			return err
		}
	}
	if !sameID(v.MedicalRecordID, existing.MedicalRecordID) {
		if err := requireOptionalRecord(s.records, v.MedicalRecordID); err != nil {
			return err
		}
	}
	v.Status = existing.Status
	v.DateAdministered = existing.DateAdministered
	v.SideEffects = existing.SideEffects
	v.CreatedAt = existing.CreatedAt
	return s.repo.Update(v)
}

// Complete marks a scheduled vaccination as given now by veterinarianID.
func (s *VaccinationService) Complete(id, veterinarianID uint, sideEffects, authHeader string) (domain.Vaccination, error) {
	v, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Vaccination{}, mapNotFound(err, "vaccination")
	}
	if v.Status != domain.VaccinationStatusScheduled {
		return domain.Vaccination{}, conflict("only scheduled vaccinations can be completed")
	}
	if err := s.refs.CheckVeterinarian(veterinarianID, authHeader); err != nil {
		return domain.Vaccination{}, err
	}
	now := s.now()
	v.Status = domain.VaccinationStatusCompleted
	v.DateAdministered = &now
	v.VeterinarianID = &veterinarianID
	v.SideEffects = sideEffects
	if err := s.repo.Update(&v); err != nil {
		return domain.Vaccination{}, err
	}
	return v, nil
}

// Cancel takes a scheduled vaccination off the due lists.
func (s *VaccinationService) Cancel(id uint) (domain.Vaccination, error) {
	v, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Vaccination{}, mapNotFound(err, "vaccination")
	}
	if v.Status != domain.VaccinationStatusScheduled {
		return domain.Vaccination{}, conflict("only scheduled vaccinations can be cancelled")
	}
	v.Status = domain.VaccinationStatusCancelled
	if err := s.repo.Update(&v); err != nil {
		return domain.Vaccination{}, err
	}
	return v, nil
}

func (s *VaccinationService) Delete(id uint) error {
	return mapNotFound(s.repo.Delete(id), "vaccination")
}

// sameID reports whether two optional IDs are equal.
func sameID(a, b *uint) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
