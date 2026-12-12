package application

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vet-go/appointment-service/domain"
	"github.com/vet-go/shared/events"
)

func requireStatus(t *testing.T, err error, status int) {
	t.Helper()
	var svcErr *ServiceError
	if !errors.As(err, &svcErr) {
		t.Fatalf("expected *ServiceError with status %d, got %T: %v", status, err, err)
	}
	if svcErr.Status != status {
		t.Fatalf("status = %d (%s), want %d", svcErr.Status, svcErr.Message, status)
	}
}

func requireNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

var fixedNow = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

type fakeAppointments struct{ rows map[uint]domain.Appointment }

func (f *fakeAppointments) FindAll() ([]domain.Appointment, error) { return nil, nil }
func (f *fakeAppointments) FindByID(id uint) (domain.Appointment, error) {
	a, ok := f.rows[id]
	if !ok {
		return a, domain.ErrNotFound
	}
	return a, nil
}
func (f *fakeAppointments) FindByPetID(uint) ([]domain.Appointment, error)    { return nil, nil }
func (f *fakeAppointments) FindByClientID(uint) ([]domain.Appointment, error) { return nil, nil }
func (f *fakeAppointments) FindByVeterinarianID(vetID uint) ([]domain.Appointment, error) {
	var out []domain.Appointment
	for _, a := range f.rows {
		if a.VeterinarianID == vetID {
			out = append(out, a)
		}
	}
	return out, nil
}
func (f *fakeAppointments) FindByDateRange(time.Time, time.Time) ([]domain.Appointment, error) {
	return nil, nil
}
func (f *fakeAppointments) FindByStatus(domain.AppointmentStatus) ([]domain.Appointment, error) {
	return nil, nil
}
func (f *fakeAppointments) Create(a *domain.Appointment) error {
	a.ID = uint(len(f.rows) + 1)
	f.rows[a.ID] = *a
	return nil
}
func (f *fakeAppointments) Update(a *domain.Appointment) error { f.rows[a.ID] = *a; return nil }
func (f *fakeAppointments) Delete(id uint) error               { delete(f.rows, id); return nil }
func (f *fakeAppointments) DeleteByPetID(petID uint) (int64, error) {
	var n int64
	for id, a := range f.rows {
		if a.PetID == petID {
			delete(f.rows, id)
			n++
		}
	}
	return n, nil
}

type fakeVets struct{ rows map[uint]domain.Veterinarian }

func (f *fakeVets) FindAll() ([]domain.Veterinarian, error) { return nil, nil }
func (f *fakeVets) FindByID(id uint) (domain.Veterinarian, error) {
	v, ok := f.rows[id]
	if !ok {
		return v, domain.ErrNotFound
	}
	return v, nil
}
func (f *fakeVets) FindActive() ([]domain.Veterinarian, error)            { return nil, nil }
func (f *fakeVets) FindBySpecialty(string) ([]domain.Veterinarian, error) { return nil, nil }
func (f *fakeVets) FindConflicting(email, license string, exclude uint) (domain.Veterinarian, error) {
	for _, v := range f.rows {
		if v.ID != exclude && (v.Email == email || v.LicenseNumber == license) {
			return v, nil
		}
	}
	return domain.Veterinarian{}, domain.ErrNotFound
}
func (f *fakeVets) Create(v *domain.Veterinarian) error {
	v.ID = uint(len(f.rows) + 1)
	f.rows[v.ID] = *v
	return nil
}
func (f *fakeVets) Update(v *domain.Veterinarian) error { f.rows[v.ID] = *v; return nil }
func (f *fakeVets) Delete(id uint) error                { delete(f.rows, id); return nil }

// fakePets: pet 1 belongs to client 1.
type fakePets struct{}

func (fakePets) CheckPetOwner(petID, clientID uint, _ string) error {
	if petID != 1 {
		return badRequest("pet not found")
	}
	if clientID != 1 {
		return badRequest("pet does not belong to the specified client")
	}
	return nil
}

func fixture() (*AppointmentService, *fakeAppointments, *fakeVets) {
	appts := &fakeAppointments{rows: map[uint]domain.Appointment{}}
	vets := &fakeVets{rows: map[uint]domain.Veterinarian{
		1: {ID: 1, Email: "a@vet.test", LicenseNumber: "L-1", IsActive: true},
		2: {ID: 2, Email: "b@vet.test", LicenseNumber: "L-2", IsActive: false},
	}}
	svc := NewAppointmentService(appts, vets, fakePets{})
	svc.now = func() time.Time { return fixedNow }
	return svc, appts, vets
}

func booking() domain.Appointment {
	return domain.Appointment{PetID: 1, ClientID: 1, VeterinarianID: 1, AppointmentDate: fixedNow.Add(48 * time.Hour), Reason: "Annual checkup"}
}

func TestAppointmentCreate(t *testing.T) {
	svc, appts, _ := fixture()
	a := booking()
	requireNoErr(t, svc.Create(&a, ""))
	if a.ID == 0 || a.Status != domain.StatusScheduled {
		t.Fatalf("unexpected created appointment: %+v", a)
	}

	cases := map[string]func(*domain.Appointment){
		"date in the past":      func(a *domain.Appointment) { a.AppointmentDate = fixedNow.Add(-time.Hour) },
		"unknown veterinarian":  func(a *domain.Appointment) { a.VeterinarianID = 99 },
		"inactive veterinarian": func(a *domain.Appointment) { a.VeterinarianID = 2 },
		"unknown pet":           func(a *domain.Appointment) { a.PetID = 99 },
		"pet of other client":   func(a *domain.Appointment) { a.ClientID = 2 },
		"starts completed":      func(a *domain.Appointment) { a.Status = domain.StatusCompleted },
	}
	for name, mutate := range cases {
		t.Run("rejects "+name, func(t *testing.T) {
			before := len(appts.rows)
			b := booking()
			mutate(&b)
			requireStatus(t, svc.Create(&b, ""), http.StatusBadRequest)
			if len(appts.rows) != before {
				t.Fatal("nothing should have been stored")
			}
		})
	}
}

func TestFinishedAppointmentsAreFrozen(t *testing.T) {
	svc, _, _ := fixture()
	a := booking()
	requireNoErr(t, svc.Create(&a, ""))

	_, err := svc.UpdateStatus(a.ID, "bogus")
	requireStatus(t, err, http.StatusBadRequest)

	done, err := svc.UpdateStatus(a.ID, domain.StatusCompleted)
	requireNoErr(t, err)
	if done.Status != domain.StatusCompleted {
		t.Fatalf("status = %q", done.Status)
	}

	_, err = svc.UpdateStatus(a.ID, domain.StatusScheduled)
	requireStatus(t, err, http.StatusConflict)
	edit := booking()
	edit.ID = a.ID
	requireStatus(t, svc.Update(&edit, ""), http.StatusConflict)

	_, err = svc.UpdateStatus(404, domain.StatusCompleted)
	requireStatus(t, err, http.StatusNotFound)
}

func TestVeterinarianRules(t *testing.T) {
	svc, appts, vets := fixture()
	vetSvc := NewVeterinarianService(vets, appts)

	requireStatus(t, vetSvc.Create(&domain.Veterinarian{Email: "a@vet.test", LicenseNumber: "L-9"}), http.StatusConflict)
	requireStatus(t, vetSvc.Create(&domain.Veterinarian{Email: "z@vet.test", LicenseNumber: "L-1"}), http.StatusConflict)
	requireNoErr(t, vetSvc.Update(&domain.Veterinarian{ID: 1, Email: "a@vet.test", LicenseNumber: "L-1", IsActive: true}))

	a := booking()
	requireNoErr(t, svc.Create(&a, ""))
	requireStatus(t, vetSvc.Delete(1), http.StatusConflict)
	requireNoErr(t, vetSvc.Delete(2))
	requireStatus(t, vetSvc.Delete(404), http.StatusNotFound)
}

func TestHTTPPetCheckerForwardsAuth(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if gotAuth == "" {
			w.WriteHeader(http.StatusUnauthorized) // client-service requires auth
			return
		}
		switch r.URL.Path {
		case "/api/v1/pets/1":
			_, _ = w.Write([]byte(`{"status":"success","data":{"pet_id":1,"client_id":7}}`))
		case "/api/v1/pets/500":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	pets := NewHTTPPetChecker(srv.URL)

	requireNoErr(t, pets.CheckPetOwner(1, 7, "Bearer tok"))
	if gotAuth != "Bearer tok" {
		t.Fatalf("forwarded Authorization = %q", gotAuth)
	}
	requireStatus(t, pets.CheckPetOwner(1, 8, "Bearer tok"), http.StatusBadRequest)
	requireStatus(t, pets.CheckPetOwner(2, 7, "Bearer tok"), http.StatusBadRequest)
	requireStatus(t, pets.CheckPetOwner(500, 7, "Bearer tok"), http.StatusBadGateway)
}

func TestPetDeletedRemovesOnlyThatPetsAppointments(t *testing.T) {
	svc, appts, _ := fixture()
	appts.rows[1] = domain.Appointment{ID: 1, PetID: 5}
	appts.rows[2] = domain.Appointment{ID: 2, PetID: 5}
	appts.rows[3] = domain.Appointment{ID: 3, PetID: 6}

	event := events.New(events.PetDeleted)
	event.PetID = 5
	if err := svc.HandlePetDeleted(event); err != nil {
		t.Fatal(err)
	}
	// Delivery is at least once: a repeat must succeed and change nothing.
	if err := svc.HandlePetDeleted(event); err != nil {
		t.Fatal(err)
	}
	if len(appts.rows) != 1 || appts.rows[3].PetID != 6 {
		t.Fatalf("remaining appointments: %v", appts.rows)
	}
}
