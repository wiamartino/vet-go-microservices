package repositories

import (
	"time"

	"gorm.io/gorm/clause"

	"github.com/vet-go/appointment-service/domain"
	"github.com/vet-go/appointment-service/infrastructure/database"
)

type AppointmentRepository struct {
	db *database.DB
}

func NewAppointmentRepository(db *database.DB) *AppointmentRepository {
	return &AppointmentRepository{db: db}
}

func (r *AppointmentRepository) FindAll() ([]domain.Appointment, error) {
	var appointments []domain.Appointment
	if err := r.db.Preload("Veterinarian").Find(&appointments).Error; err != nil {
		return nil, err
	}
	return appointments, nil
}

func (r *AppointmentRepository) FindByID(id uint) (domain.Appointment, error) {
	var appointment domain.Appointment
	if err := r.db.Preload("Veterinarian").First(&appointment, id).Error; err != nil {
		return domain.Appointment{}, mapErr(err)
	}
	return appointment, nil
}

func (r *AppointmentRepository) FindByPetID(petID uint) ([]domain.Appointment, error) {
	var appointments []domain.Appointment
	if err := r.db.Preload("Veterinarian").Where("pet_id = ?", petID).Find(&appointments).Error; err != nil {
		return nil, err
	}
	return appointments, nil
}

func (r *AppointmentRepository) FindByClientID(clientID uint) ([]domain.Appointment, error) {
	var appointments []domain.Appointment
	if err := r.db.Preload("Veterinarian").Where("client_id = ?", clientID).Find(&appointments).Error; err != nil {
		return nil, err
	}
	return appointments, nil
}

func (r *AppointmentRepository) FindByVeterinarianID(vetID uint) ([]domain.Appointment, error) {
	var appointments []domain.Appointment
	if err := r.db.Preload("Veterinarian").Where("veterinarian_id = ?", vetID).Find(&appointments).Error; err != nil {
		return nil, err
	}
	return appointments, nil
}

func (r *AppointmentRepository) FindByDateRange(start, end time.Time) ([]domain.Appointment, error) {
	var appointments []domain.Appointment
	if err := r.db.Preload("Veterinarian").
		Where("appointment_date BETWEEN ? AND ?", start, end).
		Find(&appointments).Error; err != nil {
		return nil, err
	}
	return appointments, nil
}

func (r *AppointmentRepository) FindByStatus(status domain.AppointmentStatus) ([]domain.Appointment, error) {
	var appointments []domain.Appointment
	if err := r.db.Preload("Veterinarian").Where("status = ?", status).Find(&appointments).Error; err != nil {
		return nil, err
	}
	return appointments, nil
}

func (r *AppointmentRepository) Create(appointment *domain.Appointment) error {
	return r.db.Omit(clause.Associations).Create(appointment).Error
}

func (r *AppointmentRepository) Update(appointment *domain.Appointment) error {
	return r.db.Omit("CreatedAt", clause.Associations).Save(appointment).Error
}

func (r *AppointmentRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Appointment{}, id).Error
}

// DeleteByPetID deletes every appointment of a pet and returns how many.
func (r *AppointmentRepository) DeleteByPetID(petID uint) (int64, error) {
	res := r.db.Where("pet_id = ?", petID).Delete(&domain.Appointment{})
	return res.RowsAffected, res.Error
}
