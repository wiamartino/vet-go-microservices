package application_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"go-vet/application"
	"go-vet/domain"
	"go-vet/tests/mocks"
	"go-vet/utils"
)

func requireAppErrorStatus(t *testing.T, err error, status int) {
	t.Helper()
	var appErr *utils.AppError
	require.True(t, errors.As(err, &appErr), "expected *utils.AppError, got %T: %v", err, err)
	assert.Equal(t, status, appErr.StatusCode())
}

func TestSurgeryService(t *testing.T) {
	t.Run("GetScheduledSurgeries - end date is inclusive (whole day)", func(t *testing.T) {
		mockRepo := new(mocks.MockSurgeryRepository)
		service := application.NewSurgeryService(mockRepo)

		start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
		// Repository range is half-open, so it must receive the day after end.
		mockRepo.On("FindScheduledSurgeries", start, time.Date(2027, 1, 11, 0, 0, 0, 0, time.UTC)).
			Return([]domain.Surgery{}, nil)

		_, err := service.GetScheduledSurgeries(start, end)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("GetScheduledSurgeries - same start and end day is valid", func(t *testing.T) {
		mockRepo := new(mocks.MockSurgeryRepository)
		service := application.NewSurgeryService(mockRepo)
		day := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
		mockRepo.On("FindScheduledSurgeries", day, day.AddDate(0, 0, 1)).Return([]domain.Surgery{}, nil)

		_, err := service.GetScheduledSurgeries(day, day)

		assert.NoError(t, err)
	})

	t.Run("GetScheduledSurgeries - start after end is a bad request", func(t *testing.T) {
		service := application.NewSurgeryService(new(mocks.MockSurgeryRepository))

		_, err := service.GetScheduledSurgeries(
			time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))

		requireAppErrorStatus(t, err, http.StatusBadRequest)
	})

	for _, status := range []domain.SurgeryStatus{domain.SurgeryStatusCancelled, domain.SurgeryStatusCompleted} {
		t.Run("CompleteSurgery - rejects "+string(status)+" surgery", func(t *testing.T) {
			mockRepo := new(mocks.MockSurgeryRepository)
			service := application.NewSurgeryService(mockRepo)
			mockRepo.On("FindByID", uint(1)).Return(domain.Surgery{SurgeryID: 1, Status: status}, nil)

			err := service.CompleteSurgery(1, "notes", "")

			requireAppErrorStatus(t, err, http.StatusConflict)
			mockRepo.AssertNotCalled(t, "Update", mock.Anything)
		})
	}

	for _, status := range []domain.SurgeryStatus{domain.SurgeryStatusScheduled, domain.SurgeryStatusInProgress} {
		t.Run("CompleteSurgery - completes "+string(status)+" surgery", func(t *testing.T) {
			mockRepo := new(mocks.MockSurgeryRepository)
			service := application.NewSurgeryService(mockRepo)
			mockRepo.On("FindByID", uint(1)).Return(domain.Surgery{SurgeryID: 1, Status: status}, nil)
			mockRepo.On("Update", mock.MatchedBy(func(s *domain.Surgery) bool {
				return s.Status == domain.SurgeryStatusCompleted && s.ActualDate != nil
			})).Return(nil)

			err := service.CompleteSurgery(1, "notes", "")

			assert.NoError(t, err)
			mockRepo.AssertExpectations(t)
		})
	}

	t.Run("CancelSurgery - already cancelled is a conflict", func(t *testing.T) {
		mockRepo := new(mocks.MockSurgeryRepository)
		service := application.NewSurgeryService(mockRepo)
		mockRepo.On("FindByID", uint(1)).Return(domain.Surgery{SurgeryID: 1, Status: domain.SurgeryStatusCancelled}, nil)

		requireAppErrorStatus(t, service.CancelSurgery(1), http.StatusConflict)
	})

	t.Run("StartSurgery - missing surgery is not found", func(t *testing.T) {
		mockRepo := new(mocks.MockSurgeryRepository)
		service := application.NewSurgeryService(mockRepo)
		mockRepo.On("FindByID", uint(9)).Return(domain.Surgery{}, errors.New("record not found"))

		requireAppErrorStatus(t, service.StartSurgery(9), http.StatusNotFound)
	})
}
