package repositories

import (
	"time"

	"gorm.io/gorm/clause"

	"github.com/vet-go/medical-service/domain"
	"github.com/vet-go/medical-service/infrastructure/database"
)

// MedicalRecordRepository implementation
type MedicalRecordRepository struct {
	db *database.DB
}

func NewMedicalRecordRepository(db *database.DB) *MedicalRecordRepository {
	return &MedicalRecordRepository{db: db}
}

func (r *MedicalRecordRepository) FindAll() ([]domain.MedicalRecord, error) {
	var records []domain.MedicalRecord
	if err := r.db.Preload("Treatments").Preload("Medications").Preload("Vaccinations").Preload("Surgeries").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *MedicalRecordRepository) FindByID(id uint) (domain.MedicalRecord, error) {
	var record domain.MedicalRecord
	if err := r.db.Preload("Treatments").Preload("Medications").Preload("Vaccinations").Preload("Surgeries").First(&record, id).Error; err != nil {
		return domain.MedicalRecord{}, err
	}
	return record, nil
}

func (r *MedicalRecordRepository) FindByPetID(petID uint) ([]domain.MedicalRecord, error) {
	var records []domain.MedicalRecord
	if err := r.db.Where("pet_id = ?", petID).Preload("Treatments").Preload("Medications").Preload("Vaccinations").Preload("Surgeries").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *MedicalRecordRepository) FindByAppointmentID(appointmentID uint) (domain.MedicalRecord, error) {
	var record domain.MedicalRecord
	if err := r.db.Where("appointment_id = ?", appointmentID).Preload("Treatments").Preload("Medications").Preload("Vaccinations").Preload("Surgeries").First(&record).Error; err != nil {
		return domain.MedicalRecord{}, err
	}
	return record, nil
}

func (r *MedicalRecordRepository) FindByDateRange(start, end time.Time) ([]domain.MedicalRecord, error) {
	var records []domain.MedicalRecord
	if err := r.db.Where("date BETWEEN ? AND ?", start, end).Preload("Treatments").Preload("Medications").Preload("Vaccinations").Preload("Surgeries").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *MedicalRecordRepository) Create(record *domain.MedicalRecord) error {
	return r.db.Create(record).Error
}

func (r *MedicalRecordRepository) Update(record *domain.MedicalRecord) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(record).Error
}

func (r *MedicalRecordRepository) Delete(id uint) error {
	return r.db.Delete(&domain.MedicalRecord{}, id).Error
}

// TreatmentRepository implementation
type TreatmentRepository struct {
	db *database.DB
}

func NewTreatmentRepository(db *database.DB) *TreatmentRepository {
	return &TreatmentRepository{db: db}
}

func (r *TreatmentRepository) FindAll() ([]domain.Treatment, error) {
	var treatments []domain.Treatment
	if err := r.db.Find(&treatments).Error; err != nil {
		return nil, err
	}
	return treatments, nil
}

func (r *TreatmentRepository) FindByID(id uint) (domain.Treatment, error) {
	var treatment domain.Treatment
	if err := r.db.First(&treatment, id).Error; err != nil {
		return domain.Treatment{}, err
	}
	return treatment, nil
}

func (r *TreatmentRepository) FindByMedicalRecordID(recordID uint) ([]domain.Treatment, error) {
	var treatments []domain.Treatment
	if err := r.db.Where("medical_record_id = ?", recordID).Find(&treatments).Error; err != nil {
		return nil, err
	}
	return treatments, nil
}

func (r *TreatmentRepository) Create(treatment *domain.Treatment) error {
	return r.db.Create(treatment).Error
}

func (r *TreatmentRepository) Update(treatment *domain.Treatment) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(treatment).Error
}

func (r *TreatmentRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Treatment{}, id).Error
}

// MedicationRepository implementation
type MedicationRepository struct {
	db *database.DB
}

func NewMedicationRepository(db *database.DB) *MedicationRepository {
	return &MedicationRepository{db: db}
}

func (r *MedicationRepository) FindAll() ([]domain.Medication, error) {
	var medications []domain.Medication
	if err := r.db.Find(&medications).Error; err != nil {
		return nil, err
	}
	return medications, nil
}

func (r *MedicationRepository) FindByID(id uint) (domain.Medication, error) {
	var medication domain.Medication
	if err := r.db.First(&medication, id).Error; err != nil {
		return domain.Medication{}, err
	}
	return medication, nil
}

func (r *MedicationRepository) FindByMedicalRecordID(recordID uint) ([]domain.Medication, error) {
	var medications []domain.Medication
	if err := r.db.Where("medical_record_id = ?", recordID).Find(&medications).Error; err != nil {
		return nil, err
	}
	return medications, nil
}

func (r *MedicationRepository) FindActive() ([]domain.Medication, error) {
	var medications []domain.Medication
	now := time.Now()
	if err := r.db.Where("start_date <= ? AND (end_date IS NULL OR end_date >= ?)", now, now).Find(&medications).Error; err != nil {
		return nil, err
	}
	return medications, nil
}

func (r *MedicationRepository) Create(medication *domain.Medication) error {
	return r.db.Create(medication).Error
}

func (r *MedicationRepository) Update(medication *domain.Medication) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(medication).Error
}

func (r *MedicationRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Medication{}, id).Error
}

// VaccinationRepository implementation
type VaccinationRepository struct {
	db *database.DB
}

func NewVaccinationRepository(db *database.DB) *VaccinationRepository {
	return &VaccinationRepository{db: db}
}

func (r *VaccinationRepository) FindAll() ([]domain.Vaccination, error) {
	var vaccinations []domain.Vaccination
	if err := r.db.Find(&vaccinations).Error; err != nil {
		return nil, err
	}
	return vaccinations, nil
}

func (r *VaccinationRepository) FindByID(id uint) (domain.Vaccination, error) {
	var vaccination domain.Vaccination
	if err := r.db.First(&vaccination, id).Error; err != nil {
		return domain.Vaccination{}, err
	}
	return vaccination, nil
}

func (r *VaccinationRepository) FindByMedicalRecordID(recordID uint) ([]domain.Vaccination, error) {
	var vaccinations []domain.Vaccination
	if err := r.db.Where("medical_record_id = ?", recordID).Find(&vaccinations).Error; err != nil {
		return nil, err
	}
	return vaccinations, nil
}

func (r *VaccinationRepository) FindUpcoming(daysAhead int) ([]domain.Vaccination, error) {
	var vaccinations []domain.Vaccination
	futureDate := time.Now().AddDate(0, 0, daysAhead)
	if err := r.db.Where("next_due_date <= ? AND next_due_date >= ?", futureDate, time.Now()).Find(&vaccinations).Error; err != nil {
		return nil, err
	}
	return vaccinations, nil
}

func (r *VaccinationRepository) Create(vaccination *domain.Vaccination) error {
	return r.db.Create(vaccination).Error
}

func (r *VaccinationRepository) Update(vaccination *domain.Vaccination) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(vaccination).Error
}

func (r *VaccinationRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Vaccination{}, id).Error
}

// SurgeryRepository implementation
type SurgeryRepository struct {
	db *database.DB
}

func NewSurgeryRepository(db *database.DB) *SurgeryRepository {
	return &SurgeryRepository{db: db}
}

func (r *SurgeryRepository) FindAll() ([]domain.Surgery, error) {
	var surgeries []domain.Surgery
	if err := r.db.Find(&surgeries).Error; err != nil {
		return nil, err
	}
	return surgeries, nil
}

func (r *SurgeryRepository) FindByID(id uint) (domain.Surgery, error) {
	var surgery domain.Surgery
	if err := r.db.First(&surgery, id).Error; err != nil {
		return domain.Surgery{}, err
	}
	return surgery, nil
}

func (r *SurgeryRepository) FindByMedicalRecordID(recordID uint) ([]domain.Surgery, error) {
	var surgeries []domain.Surgery
	if err := r.db.Where("medical_record_id = ?", recordID).Find(&surgeries).Error; err != nil {
		return nil, err
	}
	return surgeries, nil
}

func (r *SurgeryRepository) FindByType(surgeryType domain.SurgeryType) ([]domain.Surgery, error) {
	var surgeries []domain.Surgery
	if err := r.db.Where("type = ?", surgeryType).Find(&surgeries).Error; err != nil {
		return nil, err
	}
	return surgeries, nil
}

func (r *SurgeryRepository) Create(surgery *domain.Surgery) error {
	return r.db.Create(surgery).Error
}

func (r *SurgeryRepository) Update(surgery *domain.Surgery) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(surgery).Error
}

func (r *SurgeryRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Surgery{}, id).Error
}
