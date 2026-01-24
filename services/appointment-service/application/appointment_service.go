package application

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/vet-go/appointment-service/domain"
	"github.com/vet-go/shared/httpclient"
)

type AppointmentService struct {
	repo          domain.AppointmentRepository
	clientService string
}

func NewAppointmentService(repo domain.AppointmentRepository) *AppointmentService {
	clientServiceURL := os.Getenv("CLIENT_SERVICE_URL")
	if clientServiceURL == "" {
		clientServiceURL = "http://localhost:8082"
	}

	return &AppointmentService{
		repo:          repo,
		clientService: clientServiceURL,
	}
}

// validatePetAndClient validates that the pet and client exist via Client Service
func (s *AppointmentService) validatePetAndClient(petID, clientID uint) error {
	client := httpclient.NewHTTPClient()

	// Validate Pet exists
	petURL := fmt.Sprintf("%s/api/v1/pets/%d", s.clientService, petID)
	petReq, err := http.NewRequest("GET", petURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create pet validation request: %w", err)
	}

	petResp, err := client.Do(petReq)
	if err != nil {
		logrus.WithError(err).Error("Failed to validate pet with client service")
		return errors.New("client service unavailable")
	}
	defer petResp.Body.Close()

	if petResp.StatusCode != http.StatusOK {
		return fmt.Errorf("pet with ID %d not found", petID)
	}

	// Parse pet response to verify it belongs to the client
	var petData struct {
		Data struct {
			ClientID uint `json:"client_id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(petResp.Body).Decode(&petData); err != nil {
		logrus.WithError(err).Error("Failed to parse pet response")
		return errors.New("failed to validate pet")
	}

	if petData.Data.ClientID != clientID {
		return fmt.Errorf("pet %d does not belong to client %d", petID, clientID)
	}

	return nil
}

func (s *AppointmentService) FindAll() ([]domain.Appointment, error) {
	return s.repo.FindAll()
}

func (s *AppointmentService) FindByID(id uint) (domain.Appointment, error) {
	if id == 0 {
		return domain.Appointment{}, errors.New("invalid appointment ID")
	}
	return s.repo.FindByID(id)
}

func (s *AppointmentService) FindByPetID(petID uint) ([]domain.Appointment, error) {
	if petID == 0 {
		return nil, errors.New("invalid pet ID")
	}
	return s.repo.FindByPetID(petID)
}

func (s *AppointmentService) FindByClientID(clientID uint) ([]domain.Appointment, error) {
	if clientID == 0 {
		return nil, errors.New("invalid client ID")
	}
	return s.repo.FindByClientID(clientID)
}

func (s *AppointmentService) FindByVeterinarianID(vetID uint) ([]domain.Appointment, error) {
	if vetID == 0 {
		return nil, errors.New("invalid veterinarian ID")
	}
	return s.repo.FindByVeterinarianID(vetID)
}

func (s *AppointmentService) FindByDateRange(start, end time.Time) ([]domain.Appointment, error) {
	if start.After(end) {
		return nil, errors.New("start date must be before end date")
	}
	return s.repo.FindByDateRange(start, end)
}

func (s *AppointmentService) FindByStatus(status domain.AppointmentStatus) ([]domain.Appointment, error) {
	return s.repo.FindByStatus(status)
}

func (s *AppointmentService) Create(appointment *domain.Appointment) error {
	// Validation
	if appointment.PetID == 0 {
		return errors.New("pet ID is required")
	}
	if appointment.ClientID == 0 {
		return errors.New("client ID is required")
	}
	if appointment.VeterinarianID == 0 {
		return errors.New("veterinarian ID is required")
	}
	if appointment.AppointmentDate.IsZero() {
		return errors.New("appointment date is required")
	}
	if appointment.Reason == "" {
		return errors.New("reason is required")
	}

	// Validate appointment is in the future
	if appointment.AppointmentDate.Before(time.Now()) {
		return errors.New("appointment date must be in the future")
	}

	// Validate pet and client exist
	if err := s.validatePetAndClient(appointment.PetID, appointment.ClientID); err != nil {
		return err
	}

	// Set default status if not provided
	if appointment.Status == "" {
		appointment.Status = domain.StatusScheduled
	}

	return s.repo.Create(appointment)
}

func (s *AppointmentService) Update(appointment *domain.Appointment) error {
	// Validation
	if appointment.ID == 0 {
		return errors.New("invalid appointment ID")
	}

	// Check if exists
	existing, err := s.repo.FindByID(appointment.ID)
	if err != nil {
		return errors.New("appointment not found")
	}

	// Prevent updating completed or cancelled appointments
	if existing.Status == domain.StatusCompleted || existing.Status == domain.StatusCancelled {
		return fmt.Errorf("cannot update appointment with status %s", existing.Status)
	}

	return s.repo.Update(appointment)
}

func (s *AppointmentService) Delete(id uint) error {
	if id == 0 {
		return errors.New("invalid appointment ID")
	}

	// Check if exists
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("appointment not found")
	}

	return s.repo.Delete(id)
}

func (s *AppointmentService) UpdateStatus(id uint, status domain.AppointmentStatus) error {
	if id == 0 {
		return errors.New("invalid appointment ID")
	}

	appointment, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("appointment not found")
	}

	appointment.Status = status
	return s.repo.Update(&appointment)
}
