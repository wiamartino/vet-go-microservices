package repositories

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vet-go/client-service/domain"
	"github.com/vet-go/client-service/infrastructure/database"
)

// PetRepository implements domain.PetRepository
type PetRepository struct {
	db *database.DB
}

// NewPetRepository creates a new pet repository
func NewPetRepository(db *database.DB) *PetRepository {
	return &PetRepository{db: db}
}

// FindAll returns all pets
func (r *PetRepository) FindAll() ([]domain.Pet, error) {
	var pets []domain.Pet
	if err := r.db.Find(&pets).Error; err != nil {
		return nil, err
	}
	return pets, nil
}

// FindByID finds a pet by ID
func (r *PetRepository) FindByID(id uint) (domain.Pet, error) {
	var pet domain.Pet
	if err := r.db.First(&pet, id).Error; err != nil {
		return domain.Pet{}, mapErr(err)
	}
	return pet, nil
}

// FindByClientID finds all pets for a client
func (r *PetRepository) FindByClientID(clientID uint) ([]domain.Pet, error) {
	var pets []domain.Pet
	if err := r.db.Where("client_id = ?", clientID).Find(&pets).Error; err != nil {
		return nil, err
	}
	return pets, nil
}

// Create creates a new pet
func (r *PetRepository) Create(pet *domain.Pet) error {
	return r.db.Create(pet).Error
}

// Update updates a pet
func (r *PetRepository) Update(pet *domain.Pet) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(pet).Error
}

// Delete deletes a pet together with its allergies.
func (r *PetRepository) Delete(id uint, outbox []domain.OutboxMessage) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("pet_id = ?", id).Delete(&domain.Allergy{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&domain.Pet{}, id).Error; err != nil {
			return err
		}
		if len(outbox) == 0 {
			return nil
		}
		return tx.Create(&outbox).Error
	})
}
