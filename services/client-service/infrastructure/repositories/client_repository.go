package repositories

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vet-go/client-service/domain"
	"github.com/vet-go/client-service/infrastructure/database"
)

// ClientRepository implements domain.ClientRepository
type ClientRepository struct {
	db *database.DB
}

// NewClientRepository creates a new client repository
func NewClientRepository(db *database.DB) *ClientRepository {
	return &ClientRepository{db: db}
}

// FindAll returns all clients
func (r *ClientRepository) FindAll() ([]domain.Client, error) {
	var clients []domain.Client
	if err := r.db.Find(&clients).Error; err != nil {
		return nil, err
	}
	return clients, nil
}

// FindByID finds a client by ID
func (r *ClientRepository) FindByID(id uint) (domain.Client, error) {
	var client domain.Client
	if err := r.db.First(&client, id).Error; err != nil {
		return domain.Client{}, mapErr(err)
	}
	return client, nil
}

// FindByEmail finds a client by email
func (r *ClientRepository) FindByEmail(email string) (domain.Client, error) {
	var client domain.Client
	if err := r.db.Where("email = ?", email).First(&client).Error; err != nil {
		return domain.Client{}, mapErr(err)
	}
	return client, nil
}

// Create creates a new client
func (r *ClientRepository) Create(client *domain.Client) error {
	return r.db.Create(client).Error
}

// Update updates a client
func (r *ClientRepository) Update(client *domain.Client) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(client).Error
}

// Delete deletes a client
func (r *ClientRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Client{}, id).Error
}

// mapErr converts GORM's not-found error into domain.ErrNotFound.
func mapErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}
