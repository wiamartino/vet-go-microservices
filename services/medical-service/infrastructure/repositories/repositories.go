package repositories

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vet-go/medical-service/domain"
	"github.com/vet-go/medical-service/infrastructure/database"
)

// mapErr converts GORM's not-found error into domain.ErrNotFound.
func mapErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}

// deleteByID deletes the row with the given id, returning
// domain.ErrNotFound when no row matched.
func deleteByID(db *database.DB, model interface{}, id uint) error {
	result := db.Delete(model, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// save updates every column except CreatedAt, without touching associations.
func save(db *database.DB, value interface{}) error {
	return db.Omit("CreatedAt", clause.Associations).Save(value).Error
}

// MedicalRecordRepository implementation
type MedicalRecordRepository struct {
	db *database.DB
}

func NewMedicalRecordRepository(db *database.DB) *MedicalRecordRepository {
	return &MedicalRecordRepository{db: db}
}

func (r *MedicalRecordRepository) withChildren() *gorm.DB {
	return r.db.Preload("Treatments").Preload("Medications").Preload("Vaccinations").Preload("Surgeries")
}

func (r *MedicalRecordRepository) FindAll() ([]domain.MedicalRecord, error) {
	var records []domain.MedicalRecord
	if err := r.withChildren().Order("date DESC").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *MedicalRecordRepository) FindByID(id uint) (domain.MedicalRecord, error) {
	var record domain.MedicalRecord
	if err := r.withChildren().First(&record, id).Error; err != nil {
		return domain.MedicalRecord{}, mapErr(err)
	}
	return record, nil
}

func (r *MedicalRecordRepository) FindByPetID(petID uint) ([]domain.MedicalRecord, error) {
	var records []domain.MedicalRecord
	if err := r.withChildren().Where("pet_id = ?", petID).Order("date DESC").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (r *MedicalRecordRepository) Exists(id uint) (bool, error) {
	var count int64
	if err := r.db.Model(&domain.MedicalRecord{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *MedicalRecordRepository) Create(record *domain.MedicalRecord) error {
	return r.db.Omit(clause.Associations).Create(record).Error
}

func (r *MedicalRecordRepository) Update(record *domain.MedicalRecord) error {
	return save(r.db, record)
}

// DeleteAllForPet implements domain.MedicalRecordRepository.
func (r *MedicalRecordRepository) DeleteAllForPet(petID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		records := tx.Model(&domain.MedicalRecord{}).Select("id").Where("pet_id = ?", petID)
		if err := tx.Where("medical_record_id IN (?)", records).Delete(&domain.Treatment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("medical_record_id IN (?)", records).Delete(&domain.Medication{}).Error; err != nil {
			return err
		}
		if err := tx.Where("pet_id = ?", petID).Delete(&domain.Vaccination{}).Error; err != nil {
			return err
		}
		if err := tx.Where("pet_id = ?", petID).Delete(&domain.Surgery{}).Error; err != nil {
			return err
		}
		return tx.Where("pet_id = ?", petID).Delete(&domain.MedicalRecord{}).Error
	})
}

func (r *MedicalRecordRepository) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("medical_record_id = ?", id).Delete(&domain.Treatment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("medical_record_id = ?", id).Delete(&domain.Medication{}).Error; err != nil {
			return err
		}
		if err := tx.Model(&domain.Vaccination{}).Where("medical_record_id = ?", id).Update("medical_record_id", nil).Error; err != nil {
			return err
		}
		if err := tx.Model(&domain.Surgery{}).Where("medical_record_id = ?", id).Update("medical_record_id", nil).Error; err != nil {
			return err
		}
		return deleteByID(tx, &domain.MedicalRecord{}, id)
	})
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
	if err := r.db.Order("date DESC").Find(&treatments).Error; err != nil {
		return nil, err
	}
	return treatments, nil
}

func (r *TreatmentRepository) FindByID(id uint) (domain.Treatment, error) {
	var treatment domain.Treatment
	if err := r.db.First(&treatment, id).Error; err != nil {
		return domain.Treatment{}, mapErr(err)
	}
	return treatment, nil
}

func (r *TreatmentRepository) FindByMedicalRecordID(recordID uint) ([]domain.Treatment, error) {
	var treatments []domain.Treatment
	if err := r.db.Where("medical_record_id = ?", recordID).Order("date DESC").Find(&treatments).Error; err != nil {
		return nil, err
	}
	return treatments, nil
}

func (r *TreatmentRepository) Create(treatment *domain.Treatment) error {
	return r.db.Create(treatment).Error
}

func (r *TreatmentRepository) Update(treatment *domain.Treatment) error {
	return save(r.db, treatment)
}

func (r *TreatmentRepository) Delete(id uint) error {
	return deleteByID(r.db, &domain.Treatment{}, id)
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
	if err := r.db.Order("start_date DESC").Find(&medications).Error; err != nil {
		return nil, err
	}
	return medications, nil
}

func (r *MedicationRepository) FindByID(id uint) (domain.Medication, error) {
	var medication domain.Medication
	if err := r.db.First(&medication, id).Error; err != nil {
		return domain.Medication{}, mapErr(err)
	}
	return medication, nil
}

func (r *MedicationRepository) FindByMedicalRecordID(recordID uint) ([]domain.Medication, error) {
	var medications []domain.Medication
	if err := r.db.Where("medical_record_id = ?", recordID).Order("start_date DESC").Find(&medications).Error; err != nil {
		return nil, err
	}
	return medications, nil
}

func (r *MedicationRepository) Create(medication *domain.Medication) error {
	return r.db.Create(medication).Error
}

func (r *MedicationRepository) Update(medication *domain.Medication) error {
	return save(r.db, medication)
}

func (r *MedicationRepository) Delete(id uint) error {
	return deleteByID(r.db, &domain.Medication{}, id)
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
	if err := r.db.Order("id").Find(&vaccinations).Error; err != nil {
		return nil, err
	}
	return vaccinations, nil
}

func (r *VaccinationRepository) FindByID(id uint) (domain.Vaccination, error) {
	var vaccination domain.Vaccination
	if err := r.db.First(&vaccination, id).Error; err != nil {
		return domain.Vaccination{}, mapErr(err)
	}
	return vaccination, nil
}

func (r *VaccinationRepository) FindByPetID(petID uint) ([]domain.Vaccination, error) {
	var vaccinations []domain.Vaccination
	if err := r.db.Where("pet_id = ?", petID).Order("id").Find(&vaccinations).Error; err != nil {
		return nil, err
	}
	return vaccinations, nil
}

func (r *VaccinationRepository) FindScheduledDueBefore(t time.Time) ([]domain.Vaccination, error) {
	var vaccinations []domain.Vaccination
	err := r.db.
		Where("status = ? AND next_due_date IS NOT NULL AND next_due_date < ?", domain.VaccinationStatusScheduled, t).
		Order("next_due_date ASC").
		Find(&vaccinations).Error
	if err != nil {
		return nil, err
	}
	return vaccinations, nil
}

func (r *VaccinationRepository) Create(vaccination *domain.Vaccination) error {
	return r.db.Create(vaccination).Error
}

func (r *VaccinationRepository) Update(vaccination *domain.Vaccination) error {
	return save(r.db, vaccination)
}

func (r *VaccinationRepository) Delete(id uint) error {
	return deleteByID(r.db, &domain.Vaccination{}, id)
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
	if err := r.db.Order("surgery_date DESC").Find(&surgeries).Error; err != nil {
		return nil, err
	}
	return surgeries, nil
}

func (r *SurgeryRepository) FindByID(id uint) (domain.Surgery, error) {
	var surgery domain.Surgery
	if err := r.db.First(&surgery, id).Error; err != nil {
		return domain.Surgery{}, mapErr(err)
	}
	return surgery, nil
}

func (r *SurgeryRepository) FindByPetID(petID uint) ([]domain.Surgery, error) {
	var surgeries []domain.Surgery
	if err := r.db.Where("pet_id = ?", petID).Order("surgery_date DESC").Find(&surgeries).Error; err != nil {
		return nil, err
	}
	return surgeries, nil
}

func (r *SurgeryRepository) FindByStatus(status domain.SurgeryStatus) ([]domain.Surgery, error) {
	var surgeries []domain.Surgery
	if err := r.db.Where("status = ?", status).Order("surgery_date ASC").Find(&surgeries).Error; err != nil {
		return nil, err
	}
	return surgeries, nil
}

func (r *SurgeryRepository) FindScheduledBetween(from, to time.Time) ([]domain.Surgery, error) {
	var surgeries []domain.Surgery
	err := r.db.
		Where("surgery_date >= ? AND surgery_date < ?", from, to).
		Order("surgery_date ASC").
		Find(&surgeries).Error
	if err != nil {
		return nil, err
	}
	return surgeries, nil
}

func (r *SurgeryRepository) Create(surgery *domain.Surgery) error {
	return r.db.Create(surgery).Error
}

func (r *SurgeryRepository) Update(surgery *domain.Surgery) error {
	return save(r.db, surgery)
}

func (r *SurgeryRepository) Delete(id uint) error {
	return deleteByID(r.db, &domain.Surgery{}, id)
}
