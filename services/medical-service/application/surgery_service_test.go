package application

import (
	"net/http"
	"testing"
	"time"

	"github.com/vet-go/medical-service/domain"
)

func newSurgeryFixture() (*SurgeryService, *fakeSurgeries) {
	repo := newFakeSurgeries()
	svc := NewSurgeryService(repo, newFakeRecords(5), newFakeRefs())
	svc.now = func() time.Time { return fixedNow }
	return svc, repo
}

func scheduledSurgery(t *testing.T, svc *SurgeryService) domain.Surgery {
	t.Helper()
	s := domain.Surgery{PetID: 1, VeterinarianID: 10, Name: "Spay", SurgeryDate: fixedNow.AddDate(0, 0, 7)}
	requireNoErr(t, svc.Create(&s, ""))
	return s
}

func TestSurgeryCreate(t *testing.T) {
	t.Run("defaults type and forces scheduled status", func(t *testing.T) {
		svc, _ := newSurgeryFixture()
		s := domain.Surgery{PetID: 1, VeterinarianID: 10, Name: "Spay", SurgeryDate: fixedNow,
			Status: domain.SurgeryStatusCompleted, ActualDate: &fixedNow}
		requireNoErr(t, svc.Create(&s, ""))
		if s.Type != domain.SurgeryTypeOther || s.Status != domain.SurgeryStatusScheduled || s.ActualDate != nil {
			t.Fatalf("unexpected created surgery: %+v", s)
		}
	})

	cases := []struct {
		name string
		s    domain.Surgery
	}{
		{"invalid type", domain.Surgery{PetID: 1, VeterinarianID: 10, Name: "X", Type: "magic"}},
		{"unknown pet", domain.Surgery{PetID: 99, VeterinarianID: 10, Name: "X"}},
		{"unknown veterinarian", domain.Surgery{PetID: 1, VeterinarianID: 99, Name: "X"}},
		{"unknown medical record", domain.Surgery{PetID: 1, VeterinarianID: 10, Name: "X", MedicalRecordID: uintPtr(99)}},
	}
	for _, tc := range cases {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			svc, repo := newSurgeryFixture()
			requireStatus(t, svc.Create(&tc.s, ""), http.StatusBadRequest)
			if len(repo.rows) != 0 {
				t.Fatal("nothing should have been stored")
			}
		})
	}
}

func TestSurgeryWorkflow(t *testing.T) {
	svc, _ := newSurgeryFixture()
	s := scheduledSurgery(t, svc)

	started, err := svc.Start(s.ID)
	requireNoErr(t, err)
	if started.Status != domain.SurgeryStatusInProgress {
		t.Fatalf("status = %q, want in_progress", started.Status)
	}
	_, err = svc.Start(s.ID)
	requireStatus(t, err, http.StatusConflict)

	done, err := svc.Complete(s.ID, "rest 2 weeks", "")
	requireNoErr(t, err)
	if done.Status != domain.SurgeryStatusCompleted || done.ActualDate == nil || !done.ActualDate.Equal(fixedNow) || done.PostOpCare != "rest 2 weeks" {
		t.Fatalf("unexpected completed surgery: %+v", done)
	}

	_, err = svc.Cancel(s.ID)
	requireStatus(t, err, http.StatusConflict)
	_, err = svc.Complete(s.ID, "", "")
	requireStatus(t, err, http.StatusConflict)
	_, err = svc.Start(404)
	requireStatus(t, err, http.StatusNotFound)
}

func TestSurgeryCancelledCannotBeCompletedOrStarted(t *testing.T) {
	svc, _ := newSurgeryFixture()
	s := scheduledSurgery(t, svc)
	_, err := svc.Cancel(s.ID)
	requireNoErr(t, err)

	_, err = svc.Complete(s.ID, "", "")
	requireStatus(t, err, http.StatusConflict)
	_, err = svc.Start(s.ID)
	requireStatus(t, err, http.StatusConflict)
	_, err = svc.Cancel(s.ID)
	requireStatus(t, err, http.StatusConflict)
}

func TestSurgeryUpdateKeepsStatus(t *testing.T) {
	svc, repo := newSurgeryFixture()
	s := scheduledSurgery(t, svc)
	_, err := svc.Start(s.ID)
	requireNoErr(t, err)

	update := s
	update.Name = "Spay (laparoscopic)"
	update.Status = domain.SurgeryStatusCompleted
	requireNoErr(t, svc.Update(&update, ""))

	got := repo.rows[s.ID]
	if got.Name != "Spay (laparoscopic)" || got.Status != domain.SurgeryStatusInProgress {
		t.Fatalf("update should change the name but keep the status: %+v", got)
	}

	update.VeterinarianID = 99
	requireStatus(t, svc.Update(&update, ""), http.StatusBadRequest)
}

func TestSurgeryQueries(t *testing.T) {
	svc, repo := newSurgeryFixture()
	day := func(d int, hour int) time.Time { return time.Date(2026, 7, d, hour, 0, 0, 0, time.UTC) }
	for _, at := range []time.Time{day(1, 9), day(3, 15), day(4, 0)} {
		s := domain.Surgery{PetID: 1, VeterinarianID: 10, Name: "S", SurgeryDate: at}
		requireNoErr(t, svc.Create(&s, ""))
	}

	got, err := svc.FindScheduled(day(1, 0), day(3, 0))
	requireNoErr(t, err)
	if len(got) != 2 {
		t.Fatalf("range 1st-3rd returned %d surgeries, want 2 (the end day is inclusive)", len(got))
	}

	_, err = svc.FindScheduled(day(5, 0), day(3, 0))
	requireStatus(t, err, http.StatusBadRequest)

	_, err = svc.FindByStatus("bogus")
	requireStatus(t, err, http.StatusBadRequest)
	scheduled, err := svc.FindByStatus(domain.SurgeryStatusScheduled)
	requireNoErr(t, err)
	if len(scheduled) != len(repo.rows) {
		t.Fatalf("scheduled = %d, want %d", len(scheduled), len(repo.rows))
	}
}
