package application

import (
	"net/http"
	"testing"
	"time"

	"github.com/vet-go/medical-service/domain"
)

var fixedNow = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func newVaccinationFixture() (*VaccinationService, *fakeVaccinations, *fakeRefs) {
	repo, refs := newFakeVaccinations(), newFakeRefs()
	svc := NewVaccinationService(repo, newFakeRecords(5), refs)
	svc.now = func() time.Time { return fixedNow }
	return svc, repo, refs
}

func dueIn(days int) *time.Time {
	t := fixedNow.AddDate(0, 0, days)
	return &t
}

func TestVaccinationCreate(t *testing.T) {
	t.Run("forces scheduled status whatever is sent", func(t *testing.T) {
		svc, _, _ := newVaccinationFixture()
		v := domain.Vaccination{PetID: 1, VaccineName: "Rabies", Status: domain.VaccinationStatusCompleted}
		requireNoErr(t, svc.Create(&v, ""))
		if v.Status != domain.VaccinationStatusScheduled || v.ID == 0 {
			t.Fatalf("got status %q id %d, want scheduled with an ID", v.Status, v.ID)
		}
	})

	cases := []struct {
		name   string
		v      domain.Vaccination
		down   bool
		status int
	}{
		{"unknown pet", domain.Vaccination{PetID: 99, VaccineName: "Rabies"}, false, http.StatusBadRequest},
		{"unknown veterinarian", domain.Vaccination{PetID: 1, VaccineName: "Rabies", VeterinarianID: uintPtr(99)}, false, http.StatusBadRequest},
		{"unknown medical record", domain.Vaccination{PetID: 1, VaccineName: "Rabies", MedicalRecordID: uintPtr(99)}, false, http.StatusBadRequest},
		{"client service down", domain.Vaccination{PetID: 1, VaccineName: "Rabies"}, true, http.StatusBadGateway},
	}
	for _, tc := range cases {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			svc, repo, refs := newVaccinationFixture()
			refs.down = tc.down
			requireStatus(t, svc.Create(&tc.v, ""), tc.status)
			if len(repo.rows) != 0 {
				t.Fatal("nothing should have been stored")
			}
		})
	}
}

func TestVaccinationUpdateKeepsWorkflowFields(t *testing.T) {
	svc, repo, _ := newVaccinationFixture()
	given := fixedNow.Add(-time.Hour)
	repo.rows[1] = domain.Vaccination{ID: 1, PetID: 1, VaccineName: "Rabies",
		Status: domain.VaccinationStatusCompleted, DateAdministered: &given, SideEffects: "mild fever"}
	repo.nextID = 2

	update := domain.Vaccination{ID: 1, PetID: 1, VaccineName: "Rabies booster", Status: domain.VaccinationStatusScheduled}
	requireNoErr(t, svc.Update(&update, ""))

	got := repo.rows[1]
	if got.VaccineName != "Rabies booster" {
		t.Fatalf("editable field not updated: %q", got.VaccineName)
	}
	if got.Status != domain.VaccinationStatusCompleted || got.DateAdministered == nil || got.SideEffects != "mild fever" {
		t.Fatalf("workflow fields changed by Update: %+v", got)
	}

	requireStatus(t, svc.Update(&domain.Vaccination{ID: 42, PetID: 1, VaccineName: "x"}, ""), http.StatusNotFound)
}

func TestVaccinationComplete(t *testing.T) {
	svc, repo, _ := newVaccinationFixture()
	v := domain.Vaccination{PetID: 1, VaccineName: "Rabies"}
	requireNoErr(t, svc.Create(&v, ""))

	_, err := svc.Complete(v.ID, 99, "", "")
	requireStatus(t, err, http.StatusBadRequest)
	if repo.rows[v.ID].Status != domain.VaccinationStatusScheduled {
		t.Fatal("a failed completion must leave the vaccination scheduled")
	}

	done, err := svc.Complete(v.ID, 10, "sleepy", "")
	requireNoErr(t, err)
	if done.Status != domain.VaccinationStatusCompleted || done.DateAdministered == nil ||
		!done.DateAdministered.Equal(fixedNow) || *done.VeterinarianID != 10 || done.SideEffects != "sleepy" {
		t.Fatalf("unexpected completed vaccination: %+v", done)
	}

	_, err = svc.Complete(v.ID, 10, "", "")
	requireStatus(t, err, http.StatusConflict)
	_, err = svc.Cancel(v.ID)
	requireStatus(t, err, http.StatusConflict)
	_, err = svc.Complete(404, 10, "", "")
	requireStatus(t, err, http.StatusNotFound)
}

func TestVaccinationCancel(t *testing.T) {
	svc, _, _ := newVaccinationFixture()
	v := domain.Vaccination{PetID: 1, VaccineName: "Rabies"}
	requireNoErr(t, svc.Create(&v, ""))

	cancelled, err := svc.Cancel(v.ID)
	requireNoErr(t, err)
	if cancelled.Status != domain.VaccinationStatusCancelled {
		t.Fatalf("status = %q, want cancelled", cancelled.Status)
	}
	_, err = svc.Complete(v.ID, 10, "", "")
	requireStatus(t, err, http.StatusConflict)
}

func TestVaccinationDueAndOverdue(t *testing.T) {
	svc, repo, _ := newVaccinationFixture()
	add := func(due *time.Time, status domain.VaccinationStatus) uint {
		v := domain.Vaccination{PetID: 1, VaccineName: "V", NextDueDate: due}
		requireNoErr(t, svc.Create(&v, ""))
		if status != domain.VaccinationStatusScheduled {
			row := repo.rows[v.ID]
			row.Status = status
			repo.rows[v.ID] = row
		}
		return v.ID
	}
	overdue := add(dueIn(-3), domain.VaccinationStatusScheduled)
	soon := add(dueIn(10), domain.VaccinationStatusScheduled)
	add(dueIn(60), domain.VaccinationStatusScheduled) // beyond the window
	add(dueIn(-3), domain.VaccinationStatusCompleted) // done already
	add(dueIn(5), domain.VaccinationStatusCancelled)  // cancelled
	add(nil, domain.VaccinationStatusScheduled)       // no due date

	ids := func(vs []domain.Vaccination) []uint {
		var out []uint
		for _, v := range vs {
			out = append(out, v.ID)
		}
		return out
	}

	due, err := svc.FindDue(30)
	requireNoErr(t, err)
	if got := ids(due); len(got) != 2 || got[0] != overdue || got[1] != soon {
		t.Fatalf("due = %v, want [%d %d]", got, overdue, soon)
	}

	late, err := svc.FindOverdue()
	requireNoErr(t, err)
	if got := ids(late); len(got) != 1 || got[0] != overdue {
		t.Fatalf("overdue = %v, want [%d]", got, overdue)
	}

	_, err = svc.FindDue(-1)
	requireStatus(t, err, http.StatusBadRequest)
}
