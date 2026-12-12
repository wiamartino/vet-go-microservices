package repositories

import (
	"gorm.io/gorm/clause"

	"github.com/vet-go/client-service/domain"
	"github.com/vet-go/client-service/infrastructure/database"
)

// AllergyRepository implements domain.AllergyRepository
type AllergyRepository struct {
	db *database.DB
}

// NewAllergyRepository creates a new allergy repository
func NewAllergyRepository(db *database.DB) *AllergyRepository {
	return &AllergyRepository{db: db}
}

// FindAll returns all allergies
func (r *AllergyRepository) FindAll() ([]domain.Allergy, error) {
	var allergies []domain.Allergy
	if err := r.db.Find(&allergies).Error; err != nil {
		return nil, err
	}
	return allergies, nil
}

// FindByID finds an allergy by ID
func (r *AllergyRepository) FindByID(id uint) (domain.Allergy, error) {
	var allergy domain.Allergy
	if err := r.db.First(&allergy, id).Error; err != nil {
		return domain.Allergy{}, mapErr(err)
	}
	return allergy, nil
}

// FindBySeverity returns allergies of one severity, most recently diagnosed first.
func (r *AllergyRepository) FindBySeverity(severity domain.AllergySeverity) ([]domain.Allergy, error) {
	var allergies []domain.Allergy
	if err := r.db.Where("severity = ?", severity).Order("diagnosed_date DESC").Find(&allergies).Error; err != nil {
		return nil, err
	}
	return allergies, nil
}

// FindByPetID finds all allergies for a pet
func (r *AllergyRepository) FindByPetID(petID uint) ([]domain.Allergy, error) {
	var allergies []domain.Allergy
	if err := r.db.Where("pet_id = ?", petID).Find(&allergies).Error; err != nil {
		return nil, err
	}
	return allergies, nil
}

// FindActiveByPetID finds active allergies for a pet
func (r *AllergyRepository) FindActiveByPetID(petID uint) ([]domain.Allergy, error) {
	var allergies []domain.Allergy
	if err := r.db.Where("pet_id = ? AND is_active = ?", petID, true).Find(&allergies).Error; err != nil {
		return nil, err
	}
	return allergies, nil
}

// Create creates a new allergy
func (r *AllergyRepository) Create(allergy *domain.Allergy) error {
	return r.db.Create(allergy).Error
}

// Update updates an allergy
func (r *AllergyRepository) Update(allergy *domain.Allergy) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(allergy).Error
}

// Delete deletes an allergy
func (r *AllergyRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Allergy{}, id).Error
}
