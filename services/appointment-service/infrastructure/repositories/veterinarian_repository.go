package repositories

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vet-go/appointment-service/domain"
	"github.com/vet-go/appointment-service/infrastructure/database"
)

type VeterinarianRepository struct {
	db *database.DB
}

func NewVeterinarianRepository(db *database.DB) *VeterinarianRepository {
	return &VeterinarianRepository{db: db}
}

func (r *VeterinarianRepository) FindAll() ([]domain.Veterinarian, error) {
	var vets []domain.Veterinarian
	if err := r.db.Find(&vets).Error; err != nil {
		return nil, err
	}
	return vets, nil
}

func (r *VeterinarianRepository) FindByID(id uint) (domain.Veterinarian, error) {
	var vet domain.Veterinarian
	if err := r.db.First(&vet, id).Error; err != nil {
		return domain.Veterinarian{}, mapErr(err)
	}
	return vet, nil
}

func (r *VeterinarianRepository) FindActive() ([]domain.Veterinarian, error) {
	var vets []domain.Veterinarian
	if err := r.db.Where("is_active = ?", true).Find(&vets).Error; err != nil {
		return nil, err
	}
	return vets, nil
}

func (r *VeterinarianRepository) FindBySpecialty(specialty string) ([]domain.Veterinarian, error) {
	var vets []domain.Veterinarian
	if err := r.db.Where("specialty = ?", specialty).Find(&vets).Error; err != nil {
		return nil, err
	}
	return vets, nil
}

func (r *VeterinarianRepository) FindConflicting(email, licenseNumber string, excludeID uint) (domain.Veterinarian, error) {
	var vet domain.Veterinarian
	err := r.db.Where("(email = ? OR license_number = ?) AND id <> ?", email, licenseNumber, excludeID).First(&vet).Error
	if err != nil {
		return domain.Veterinarian{}, mapErr(err)
	}
	return vet, nil
}

func (r *VeterinarianRepository) Create(vet *domain.Veterinarian) error {
	return r.db.Create(vet).Error
}

func (r *VeterinarianRepository) Update(vet *domain.Veterinarian) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(vet).Error
}

func (r *VeterinarianRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Veterinarian{}, id).Error
}

// mapErr converts GORM's not-found error into domain.ErrNotFound.
func mapErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}
