package application

import (
	"errors"

	"github.com/vet-go/medical-service/domain"
)

// MedicalRecordService handles medical record business logic
type MedicalRecordService struct {
	repo domain.MedicalRecordRepository
}

func NewMedicalRecordService(repo domain.MedicalRecordRepository) *MedicalRecordService {
	return &MedicalRecordService{repo: repo}
}

func (s *MedicalRecordService) FindAll() ([]domain.MedicalRecord, error) {
	return s.repo.FindAll()
}

func (s *MedicalRecordService) FindByID(id uint) (domain.MedicalRecord, error) {
	if id == 0 {
		return domain.MedicalRecord{}, errors.New("invalid medical record ID")
	}
	return s.repo.FindByID(id)
}

func (s *MedicalRecordService) FindByPetID(petID uint) ([]domain.MedicalRecord, error) {
	if petID == 0 {
		return nil, errors.New("invalid pet ID")
	}
	return s.repo.FindByPetID(petID)
}

func (s *MedicalRecordService) Create(record *domain.MedicalRecord) error {
	if record.PetID == 0 {
		return errors.New("pet ID is required")
	}
	if record.ChiefComplaint == "" {
		return errors.New("chief complaint is required")
	}
	return s.repo.Create(record)
}

func (s *MedicalRecordService) Update(record *domain.MedicalRecord) error {
	if record.ID == 0 {
		return errors.New("invalid medical record ID")
	}
	_, err := s.repo.FindByID(record.ID)
	if err != nil {
		return errors.New("medical record not found")
	}
	return s.repo.Update(record)
}

func (s *MedicalRecordService) Delete(id uint) error {
	if id == 0 {
		return errors.New("invalid medical record ID")
	}
	return s.repo.Delete(id)
}

// TreatmentService handles treatment business logic
type TreatmentService struct {
	repo domain.TreatmentRepository
}

func NewTreatmentService(repo domain.TreatmentRepository) *TreatmentService {
	return &TreatmentService{repo: repo}
}

func (s *TreatmentService) Create(treatment *domain.Treatment) error {
	if treatment.Name == "" {
		return errors.New("treatment name is required")
	}
	return s.repo.Create(treatment)
}

func (s *TreatmentService) Update(treatment *domain.Treatment) error {
	if treatment.ID == 0 {
		return errors.New("invalid treatment ID")
	}
	return s.repo.Update(treatment)
}

func (s *TreatmentService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// MedicationService handles medication business logic
type MedicationService struct {
	repo domain.MedicationRepository
}

func NewMedicationService(repo domain.MedicationRepository) *MedicationService {
	return &MedicationService{repo: repo}
}

func (s *MedicationService) Create(medication *domain.Medication) error {
	if medication.Name == "" {
		return errors.New("medication name is required")
	}
	return s.repo.Create(medication)
}

func (s *MedicationService) Update(medication *domain.Medication) error {
	if medication.ID == 0 {
		return errors.New("invalid medication ID")
	}
	return s.repo.Update(medication)
}

func (s *MedicationService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// VaccinationService handles vaccination business logic
type VaccinationService struct {
	repo domain.VaccinationRepository
}

func NewVaccinationService(repo domain.VaccinationRepository) *VaccinationService {
	return &VaccinationService{repo: repo}
}

func (s *VaccinationService) Create(vaccination *domain.Vaccination) error {
	if vaccination.VaccineName == "" {
		return errors.New("vaccine name is required")
	}
	return s.repo.Create(vaccination)
}

func (s *VaccinationService) Update(vaccination *domain.Vaccination) error {
	if vaccination.ID == 0 {
		return errors.New("invalid vaccination ID")
	}
	return s.repo.Update(vaccination)
}

func (s *VaccinationService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// SurgeryService handles surgery business logic
type SurgeryService struct {
	repo domain.SurgeryRepository
}

func NewSurgeryService(repo domain.SurgeryRepository) *SurgeryService {
	return &SurgeryService{repo: repo}
}

func (s *SurgeryService) Create(surgery *domain.Surgery) error {
	if surgery.Name == "" {
		return errors.New("surgery name is required")
	}
	return s.repo.Create(surgery)
}

func (s *SurgeryService) Update(surgery *domain.Surgery) error {
	if surgery.ID == 0 {
		return errors.New("invalid surgery ID")
	}
	return s.repo.Update(surgery)
}

func (s *SurgeryService) Delete(id uint) error {
	return s.repo.Delete(id)
}
