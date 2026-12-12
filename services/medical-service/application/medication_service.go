package application

import (
	"github.com/vet-go/medical-service/domain"
)

// MedicationService handles medication business logic. Every medication
// is prescribed as part of a medical record.
type MedicationService struct {
	repo    domain.MedicationRepository
	records domain.MedicalRecordRepository
}

func NewMedicationService(repo domain.MedicationRepository, records domain.MedicalRecordRepository) *MedicationService {
	return &MedicationService{repo: repo, records: records}
}

func (s *MedicationService) FindAll() ([]domain.Medication, error) {
	return s.repo.FindAll()
}

func (s *MedicationService) FindByID(id uint) (domain.Medication, error) {
	medication, err := s.repo.FindByID(id)
	return medication, mapNotFound(err, "medication")
}

func validateMedicationDates(m *domain.Medication) error {
	if m.EndDate != nil && m.EndDate.Before(m.StartDate) {
		return badRequest("end_date must not be before start_date")
	}
	return nil
}

func (s *MedicationService) Create(medication *domain.Medication) error {
	if err := validateMedicationDates(medication); err != nil {
		return err
	}
	if err := requireRecord(s.records, medication.MedicalRecordID); err != nil {
		return err
	}
	medication.ID = 0
	return s.repo.Create(medication)
}

func (s *MedicationService) Update(medication *domain.Medication) error {
	if err := validateMedicationDates(medication); err != nil {
		return err
	}
	existing, err := s.repo.FindByID(medication.ID)
	if err != nil {
		return mapNotFound(err, "medication")
	}
	if medication.MedicalRecordID != existing.MedicalRecordID {
		if err := requireRecord(s.records, medication.MedicalRecordID); err != nil {
			return err
		}
	}
	medication.CreatedAt = existing.CreatedAt
	return s.repo.Update(medication)
}

func (s *MedicationService) Delete(id uint) error {
	return mapNotFound(s.repo.Delete(id), "medication")
}
