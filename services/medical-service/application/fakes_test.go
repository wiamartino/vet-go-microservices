package application

import (
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/vet-go/medical-service/domain"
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

// fakeRefs knows a fixed set of pets and veterinarians.
type fakeRefs struct {
	pets, vets map[uint]bool
	down       bool // simulate the owning services being unreachable
}

func newFakeRefs() *fakeRefs {
	return &fakeRefs{pets: map[uint]bool{1: true, 2: true}, vets: map[uint]bool{10: true, 11: true}}
}

func (f *fakeRefs) CheckPet(id uint, _ string) error {
	if f.down {
		return badGateway("client service unreachable")
	}
	if !f.pets[id] {
		return badRequest("pet not found")
	}
	return nil
}

func (f *fakeRefs) CheckVeterinarian(id uint, _ string) error {
	if f.down {
		return badGateway("appointment service unreachable")
	}
	if !f.vets[id] {
		return badRequest("veterinarian not found")
	}
	return nil
}

// fakeRecords is an in-memory MedicalRecordRepository.
type fakeRecords struct{ rows map[uint]domain.MedicalRecord }

func newFakeRecords(ids ...uint) *fakeRecords {
	f := &fakeRecords{rows: map[uint]domain.MedicalRecord{}}
	for _, id := range ids {
		f.rows[id] = domain.MedicalRecord{ID: id, PetID: 1}
	}
	return f
}

func (f *fakeRecords) FindAll() ([]domain.MedicalRecord, error) { return nil, nil }
func (f *fakeRecords) FindByID(id uint) (domain.MedicalRecord, error) {
	r, ok := f.rows[id]
	if !ok {
		return r, domain.ErrNotFound
	}
	return r, nil
}
func (f *fakeRecords) FindByPetID(uint) ([]domain.MedicalRecord, error) { return nil, nil }
func (f *fakeRecords) Exists(id uint) (bool, error)                     { _, ok := f.rows[id]; return ok, nil }
func (f *fakeRecords) Create(r *domain.MedicalRecord) error {
	r.ID = uint(len(f.rows) + 100)
	f.rows[r.ID] = *r
	return nil
}
func (f *fakeRecords) Update(r *domain.MedicalRecord) error { f.rows[r.ID] = *r; return nil }
func (f *fakeRecords) DeleteAllForPet(petID uint) error {
	for id, r := range f.rows {
		if r.PetID == petID {
			delete(f.rows, id)
		}
	}
	return nil
}
func (f *fakeRecords) Delete(id uint) error {
	if _, ok := f.rows[id]; !ok {
		return domain.ErrNotFound
	}
	delete(f.rows, id)
	return nil
}

// store is a generic in-memory table keyed by ID.
type store[T any] struct {
	rows   map[uint]T
	nextID uint
	getID  func(*T) *uint
}

func newStore[T any](getID func(*T) *uint) *store[T] {
	return &store[T]{rows: map[uint]T{}, nextID: 1, getID: getID}
}

func (s *store[T]) all(keep func(T) bool) []T {
	var out []T
	for _, r := range s.rows {
		if keep == nil || keep(r) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return *s.getID(&out[i]) < *s.getID(&out[j]) })
	return out
}
func (s *store[T]) find(id uint) (T, error) {
	r, ok := s.rows[id]
	if !ok {
		return r, domain.ErrNotFound
	}
	return r, nil
}
func (s *store[T]) create(r *T) error {
	*s.getID(r) = s.nextID
	s.nextID++
	s.rows[*s.getID(r)] = *r
	return nil
}
func (s *store[T]) update(r *T) error {
	if _, ok := s.rows[*s.getID(r)]; !ok {
		return domain.ErrNotFound
	}
	s.rows[*s.getID(r)] = *r
	return nil
}
func (s *store[T]) delete(id uint) error {
	if _, ok := s.rows[id]; !ok {
		return domain.ErrNotFound
	}
	delete(s.rows, id)
	return nil
}

type fakeVaccinations struct{ *store[domain.Vaccination] }

func newFakeVaccinations() *fakeVaccinations {
	return &fakeVaccinations{newStore(func(v *domain.Vaccination) *uint { return &v.ID })}
}
func (f *fakeVaccinations) FindAll() ([]domain.Vaccination, error)       { return f.all(nil), nil }
func (f *fakeVaccinations) FindByID(id uint) (domain.Vaccination, error) { return f.find(id) }
func (f *fakeVaccinations) Create(v *domain.Vaccination) error           { return f.create(v) }
func (f *fakeVaccinations) Update(v *domain.Vaccination) error           { return f.update(v) }
func (f *fakeVaccinations) Delete(id uint) error                         { return f.delete(id) }
func (f *fakeVaccinations) FindByPetID(pet uint) ([]domain.Vaccination, error) {
	return f.all(func(v domain.Vaccination) bool { return v.PetID == pet }), nil
}
func (f *fakeVaccinations) FindScheduledDueBefore(t time.Time) ([]domain.Vaccination, error) {
	return f.all(func(v domain.Vaccination) bool {
		return v.Status == domain.VaccinationStatusScheduled && v.NextDueDate != nil && v.NextDueDate.Before(t)
	}), nil
}

type fakeSurgeries struct{ *store[domain.Surgery] }

func newFakeSurgeries() *fakeSurgeries {
	return &fakeSurgeries{newStore(func(s *domain.Surgery) *uint { return &s.ID })}
}
func (f *fakeSurgeries) FindAll() ([]domain.Surgery, error)       { return f.all(nil), nil }
func (f *fakeSurgeries) FindByID(id uint) (domain.Surgery, error) { return f.find(id) }
func (f *fakeSurgeries) Create(s *domain.Surgery) error           { return f.create(s) }
func (f *fakeSurgeries) Update(s *domain.Surgery) error           { return f.update(s) }
func (f *fakeSurgeries) Delete(id uint) error                     { return f.delete(id) }
func (f *fakeSurgeries) FindByPetID(pet uint) ([]domain.Surgery, error) {
	return f.all(func(s domain.Surgery) bool { return s.PetID == pet }), nil
}
func (f *fakeSurgeries) FindByStatus(st domain.SurgeryStatus) ([]domain.Surgery, error) {
	return f.all(func(s domain.Surgery) bool { return s.Status == st }), nil
}
func (f *fakeSurgeries) FindScheduledBetween(from, to time.Time) ([]domain.Surgery, error) {
	return f.all(func(s domain.Surgery) bool { return !s.SurgeryDate.Before(from) && s.SurgeryDate.Before(to) }), nil
}

type fakeTreatments struct{ *store[domain.Treatment] }

func newFakeTreatments() *fakeTreatments {
	return &fakeTreatments{newStore(func(t *domain.Treatment) *uint { return &t.ID })}
}
func (f *fakeTreatments) FindAll() ([]domain.Treatment, error)                   { return f.all(nil), nil }
func (f *fakeTreatments) FindByID(id uint) (domain.Treatment, error)             { return f.find(id) }
func (f *fakeTreatments) Create(t *domain.Treatment) error                       { return f.create(t) }
func (f *fakeTreatments) Update(t *domain.Treatment) error                       { return f.update(t) }
func (f *fakeTreatments) Delete(id uint) error                                   { return f.delete(id) }
func (f *fakeTreatments) FindByMedicalRecordID(uint) ([]domain.Treatment, error) { return nil, nil }

type fakeMedications struct{ *store[domain.Medication] }

func newFakeMedications() *fakeMedications {
	return &fakeMedications{newStore(func(m *domain.Medication) *uint { return &m.ID })}
}
func (f *fakeMedications) FindAll() ([]domain.Medication, error)                   { return f.all(nil), nil }
func (f *fakeMedications) FindByID(id uint) (domain.Medication, error)             { return f.find(id) }
func (f *fakeMedications) Create(m *domain.Medication) error                       { return f.create(m) }
func (f *fakeMedications) Update(m *domain.Medication) error                       { return f.update(m) }
func (f *fakeMedications) Delete(id uint) error                                    { return f.delete(id) }
func (f *fakeMedications) FindByMedicalRecordID(uint) ([]domain.Medication, error) { return nil, nil }

func uintPtr(v uint) *uint { return &v }
