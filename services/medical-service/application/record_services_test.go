package application

import (
	"net/http"
	"testing"
	"time"

	"github.com/vet-go/medical-service/domain"
)

func TestTreatmentRequiresExistingRecord(t *testing.T) {
	svc := NewTreatmentService(newFakeTreatments(), newFakeRecords(5))

	requireStatus(t, svc.Create(&domain.Treatment{MedicalRecordID: 99, Name: "Wound care"}), http.StatusBadRequest)

	tr := domain.Treatment{MedicalRecordID: 5, Name: "Wound care"}
	requireNoErr(t, svc.Create(&tr))

	tr.MedicalRecordID = 99
	requireStatus(t, svc.Update(&tr), http.StatusBadRequest)
	requireStatus(t, svc.Update(&domain.Treatment{ID: 404, MedicalRecordID: 5}), http.StatusNotFound)
	requireStatus(t, svc.Delete(404), http.StatusNotFound)
	requireNoErr(t, svc.Delete(tr.ID))
}

func TestMedicationDates(t *testing.T) {
	svc := NewMedicationService(newFakeMedications(), newFakeRecords(5))
	start := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	before := start.AddDate(0, 0, -1)
	after := start.AddDate(0, 0, 14)

	requireStatus(t, svc.Create(&domain.Medication{MedicalRecordID: 5, Name: "Amoxicillin", StartDate: start, EndDate: &before}), http.StatusBadRequest)
	requireStatus(t, svc.Create(&domain.Medication{MedicalRecordID: 99, Name: "Amoxicillin", StartDate: start}), http.StatusBadRequest)

	open := domain.Medication{MedicalRecordID: 5, Name: "Amoxicillin", StartDate: start}
	requireNoErr(t, svc.Create(&open))
	bounded := domain.Medication{MedicalRecordID: 5, Name: "Amoxicillin", StartDate: start, EndDate: &after}
	requireNoErr(t, svc.Create(&bounded))
}

func TestMedicalRecordCreateChecksPet(t *testing.T) {
	records, refs := newFakeRecords(), newFakeRefs()
	svc := NewMedicalRecordService(records, refs)

	requireStatus(t, svc.Create(&domain.MedicalRecord{PetID: 99, ChiefComplaint: "limp"}, ""), http.StatusBadRequest)

	refs.down = true
	requireStatus(t, svc.Create(&domain.MedicalRecord{PetID: 1, ChiefComplaint: "limp"}, ""), http.StatusBadGateway)

	refs.down = false
	rec := domain.MedicalRecord{PetID: 1, ChiefComplaint: "limp", Treatments: []domain.Treatment{{Name: "sneaky"}}}
	requireNoErr(t, svc.Create(&rec, ""))
	if rec.Treatments != nil {
		t.Fatal("children must be created through their own endpoints, not nested in a record")
	}

	requireStatus(t, svc.Delete(404), http.StatusNotFound)
}
