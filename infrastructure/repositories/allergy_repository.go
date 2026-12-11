package repositories

import (
	"gorm.io/gorm/clause"

	"go-vet/domain"
	"go-vet/infrastructure/database"
)

// severityRankDesc orders allergies from most to least severe. Severity is
// stored as text, so a plain "severity DESC" would sort alphabetically
// (severe, moderate, mild, fatal) and put fatal allergies last.
const severityRankDesc = `CASE severity
	WHEN 'fatal' THEN 4
	WHEN 'severe' THEN 3
	WHEN 'moderate' THEN 2
	WHEN 'mild' THEN 1
	ELSE 0
END DESC`

type allergyRepository struct {
	db *database.DB
}

func NewAllergyRepository(db *database.DB) domain.AllergyRepository {
	return &allergyRepository{db: db}
}

func (r *allergyRepository) FindAll() ([]domain.Allergy, error) {
	var allergies []domain.Allergy
	err := r.db.Find(&allergies).Error
	return allergies, err
}

func (r *allergyRepository) FindByID(id uint) (domain.Allergy, error) {
	var allergy domain.Allergy
	err := r.db.First(&allergy, id).Error
	return allergy, err
}

func (r *allergyRepository) FindByPetID(petID uint) ([]domain.Allergy, error) {
	var allergies []domain.Allergy
	err := r.db.Where("pet_id = ?", petID).Order("diagnosed_date DESC").Find(&allergies).Error
	return allergies, err
}

func (r *allergyRepository) FindActiveByPetID(petID uint) ([]domain.Allergy, error) {
	var allergies []domain.Allergy
	err := r.db.Where("pet_id = ? AND is_active = ?", petID, true).Order(severityRankDesc + ", diagnosed_date DESC").Find(&allergies).Error
	return allergies, err
}

func (r *allergyRepository) FindBySeverity(severity domain.AllergySeverity) ([]domain.Allergy, error) {
	var allergies []domain.Allergy
	err := r.db.Where("severity = ? AND is_active = ?", severity, true).Order("diagnosed_date DESC").Find(&allergies).Error
	return allergies, err
}

func (r *allergyRepository) Create(allergy *domain.Allergy) error {
	return r.db.Create(allergy).Error
}

func (r *allergyRepository) Update(allergy *domain.Allergy) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(allergy).Error
}

func (r *allergyRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Allergy{}, id).Error
}
