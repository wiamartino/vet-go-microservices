package application

import (
	"time"

	"github.com/sirupsen/logrus"

	"github.com/vet-go/medical-service/domain"
	"github.com/vet-go/shared/events"
)

// MedicalRecordService handles medical record business logic
type MedicalRecordService struct {
	repo domain.MedicalRecordRepository
	refs References
}

func NewMedicalRecordService(repo domain.MedicalRecordRepository, refs References) *MedicalRecordService {
	return &MedicalRecordService{repo: repo, refs: refs}
}

func (s *MedicalRecordService) FindAll() ([]domain.MedicalRecord, error) {
	return s.repo.FindAll()
}

func (s *MedicalRecordService) FindByID(id uint) (domain.MedicalRecord, error) {
	record, err := s.repo.FindByID(id)
	return record, mapNotFound(err, "medical record")
}

func (s *MedicalRecordService) FindByPetID(petID uint) ([]domain.MedicalRecord, error) {
	return s.repo.FindByPetID(petID)
}

func (s *MedicalRecordService) Create(record *domain.MedicalRecord, authHeader string) error {
	if err := s.refs.CheckPet(record.PetID, authHeader); err != nil {
		return err
	}
	// Child records are created through their own endpoints.
	record.ID = 0
	record.Treatments, record.Medications, record.Vaccinations, record.Surgeries = nil, nil, nil, nil
	return s.repo.Create(record)
}

func (s *MedicalRecordService) Update(record *domain.MedicalRecord, authHeader string) error {
	existing, err := s.repo.FindByID(record.ID)
	if err != nil {
		return mapNotFound(err, "medical record")
	}
	if record.PetID != existing.PetID {
		if err := s.refs.CheckPet(record.PetID, authHeader); err != nil {
			return err
		}
	}
	record.CreatedAt = existing.CreatedAt
	record.UpdatedAt = time.Now()
	if err := s.repo.Update(record); err != nil {
		return err
	}
	updated, err := s.repo.FindByID(record.ID)
	if err != nil {
		return err
	}
	*record = updated
	return nil
}

func (s *MedicalRecordService) Delete(id uint) error {
	return mapNotFound(s.repo.Delete(id), "medical record")
}

// requireRecord returns a 400 error unless the medical record exists.
func requireRecord(records domain.MedicalRecordRepository, id uint) error {
	ok, err := records.Exists(id)
	if err != nil {
		return err
	}
	if !ok {
		return badRequest("medical record not found")
	}
	return nil
}

// requireOptionalRecord is requireRecord for an optional link.
func requireOptionalRecord(records domain.MedicalRecordRepository, id *uint) error {
	if id == nil {
		return nil
	}
	return requireRecord(records, *id)
}

// HandlePetDeleted deletes the medical history of a pet that client-service
// deleted: records, treatments, medications, vaccinations and surgeries.
// It is idempotent: a repeated event finds nothing to delete.
func (s *MedicalRecordService) HandlePetDeleted(event events.Event) error {
	if err := s.repo.DeleteAllForPet(event.PetID); err != nil {
		return err
	}
	logrus.WithField("pet_id", event.PetID).Info("Deleted medical history of deleted pet")
	return nil
}
