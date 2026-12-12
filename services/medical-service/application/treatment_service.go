package application

import (
	"github.com/vet-go/medical-service/domain"
)

// TreatmentService handles treatment business logic. Every treatment
// belongs to a medical record.
type TreatmentService struct {
	repo    domain.TreatmentRepository
	records domain.MedicalRecordRepository
}

func NewTreatmentService(repo domain.TreatmentRepository, records domain.MedicalRecordRepository) *TreatmentService {
	return &TreatmentService{repo: repo, records: records}
}

func (s *TreatmentService) FindAll() ([]domain.Treatment, error) {
	return s.repo.FindAll()
}

func (s *TreatmentService) FindByID(id uint) (domain.Treatment, error) {
	treatment, err := s.repo.FindByID(id)
	return treatment, mapNotFound(err, "treatment")
}

func (s *TreatmentService) Create(treatment *domain.Treatment) error {
	if err := requireRecord(s.records, treatment.MedicalRecordID); err != nil {
		return err
	}
	treatment.ID = 0
	return s.repo.Create(treatment)
}

func (s *TreatmentService) Update(treatment *domain.Treatment) error {
	existing, err := s.repo.FindByID(treatment.ID)
	if err != nil {
		return mapNotFound(err, "treatment")
	}
	if treatment.MedicalRecordID != existing.MedicalRecordID {
		if err := requireRecord(s.records, treatment.MedicalRecordID); err != nil {
			return err
		}
	}
	treatment.CreatedAt = existing.CreatedAt
	return s.repo.Update(treatment)
}

func (s *TreatmentService) Delete(id uint) error {
	return mapNotFound(s.repo.Delete(id), "treatment")
}
