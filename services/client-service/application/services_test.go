package application

import (
	"errors"
	"net/http"
	"testing"

	"github.com/vet-go/client-service/domain"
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

type fakeClients struct{ rows map[uint]domain.Client }

func (f *fakeClients) FindAll() ([]domain.Client, error) { return nil, nil }
func (f *fakeClients) FindByID(id uint) (domain.Client, error) {
	c, ok := f.rows[id]
	if !ok {
		return c, domain.ErrNotFound
	}
	return c, nil
}
func (f *fakeClients) FindByEmail(email string) (domain.Client, error) {
	for _, c := range f.rows {
		if c.Email == email {
			return c, nil
		}
	}
	return domain.Client{}, domain.ErrNotFound
}
func (f *fakeClients) Create(c *domain.Client) error {
	c.ClientID = uint(len(f.rows) + 1)
	f.rows[c.ClientID] = *c
	return nil
}
func (f *fakeClients) Update(c *domain.Client) error { f.rows[c.ClientID] = *c; return nil }
func (f *fakeClients) Delete(id uint) error          { delete(f.rows, id); return nil }

type fakePets struct {
	rows   map[uint]domain.Pet
	outbox []domain.OutboxMessage // stored with the last Delete
}

func (f *fakePets) FindAll() ([]domain.Pet, error) { return nil, nil }
func (f *fakePets) FindByID(id uint) (domain.Pet, error) {
	p, ok := f.rows[id]
	if !ok {
		return p, domain.ErrNotFound
	}
	return p, nil
}
func (f *fakePets) FindByClientID(clientID uint) ([]domain.Pet, error) {
	var out []domain.Pet
	for _, p := range f.rows {
		if p.ClientID == clientID {
			out = append(out, p)
		}
	}
	return out, nil
}
func (f *fakePets) Create(p *domain.Pet) error {
	p.PetID = uint(len(f.rows) + 1)
	f.rows[p.PetID] = *p
	return nil
}
func (f *fakePets) Update(p *domain.Pet) error { f.rows[p.PetID] = *p; return nil }
func (f *fakePets) Delete(id uint, outbox []domain.OutboxMessage) error {
	delete(f.rows, id)
	f.outbox = outbox
	return nil
}

type fakeAllergies struct{ rows map[uint]domain.Allergy }

func (f *fakeAllergies) FindAll() ([]domain.Allergy, error) { return nil, nil }
func (f *fakeAllergies) FindByID(id uint) (domain.Allergy, error) {
	a, ok := f.rows[id]
	if !ok {
		return a, domain.ErrNotFound
	}
	return a, nil
}
func (f *fakeAllergies) FindByPetID(uint) ([]domain.Allergy, error)       { return nil, nil }
func (f *fakeAllergies) FindActiveByPetID(uint) ([]domain.Allergy, error) { return nil, nil }
func (f *fakeAllergies) FindBySeverity(domain.AllergySeverity) ([]domain.Allergy, error) {
	return nil, nil
}
func (f *fakeAllergies) Create(a *domain.Allergy) error {
	a.AllergyID = uint(len(f.rows) + 1)
	f.rows[a.AllergyID] = *a
	return nil
}
func (f *fakeAllergies) Update(a *domain.Allergy) error { f.rows[a.AllergyID] = *a; return nil }
func (f *fakeAllergies) Delete(id uint) error           { delete(f.rows, id); return nil }

func fixture() (*fakeClients, *fakePets, *fakeAllergies) {
	clients := &fakeClients{rows: map[uint]domain.Client{
		1: {ClientID: 1, Email: "ana@example.com"},
		2: {ClientID: 2, Email: "bo@example.com"},
	}}
	pets := &fakePets{rows: map[uint]domain.Pet{1: {PetID: 1, ClientID: 1, Name: "Rex"}}}
	return clients, pets, &fakeAllergies{rows: map[uint]domain.Allergy{}}
}

func TestClientEmailMustBeUnique(t *testing.T) {
	clients, pets, _ := fixture()
	svc := NewClientService(clients, pets)

	requireStatus(t, svc.Create(&domain.Client{Email: "ana@example.com"}), http.StatusConflict)
	requireNoErr(t, svc.Create(&domain.Client{Email: "new@example.com"}))

	// Keeping your own email is fine; taking someone else's is not.
	requireNoErr(t, svc.Update(&domain.Client{ClientID: 1, Email: "ana@example.com"}))
	requireStatus(t, svc.Update(&domain.Client{ClientID: 1, Email: "bo@example.com"}), http.StatusConflict)
	requireStatus(t, svc.Update(&domain.Client{ClientID: 99, Email: "x@example.com"}), http.StatusNotFound)
}

func TestClientWithPetsCannotBeDeleted(t *testing.T) {
	clients, pets, _ := fixture()
	svc := NewClientService(clients, pets)

	requireStatus(t, svc.Delete(1), http.StatusConflict)
	if _, ok := clients.rows[1]; !ok {
		t.Fatal("client with pets was deleted")
	}
	requireNoErr(t, svc.Delete(2))
	requireStatus(t, svc.Delete(99), http.StatusNotFound)
}

func TestPetNeedsExistingClient(t *testing.T) {
	clients, pets, _ := fixture()
	svc := NewPetService(pets, clients, &fakeBilling{}, &fakePublisher{})

	requireStatus(t, svc.Create(&domain.Pet{Name: "Ghost", ClientID: 99}), http.StatusBadRequest)
	requireNoErr(t, svc.Create(&domain.Pet{Name: "Kit", ClientID: 2}))

	requireStatus(t, svc.Update(&domain.Pet{PetID: 1, Name: "Rex", ClientID: 99}), http.StatusBadRequest)
	requireStatus(t, svc.Update(&domain.Pet{PetID: 99, Name: "Rex", ClientID: 1}), http.StatusNotFound)
	_, err := svc.FindByClientID(99)
	requireStatus(t, err, http.StatusNotFound)
	requireStatus(t, svc.Delete(99, ""), http.StatusNotFound)
}

func TestAllergyValidationAndActivation(t *testing.T) {
	_, pets, allergies := fixture()
	svc := NewAllergyService(allergies, pets)

	valid := func() domain.Allergy {
		return domain.Allergy{PetID: 1, Allergen: "Chicken", AllergyType: domain.AllergyTypeFood, Severity: domain.AllergySeverityMild, IsActive: true}
	}

	bad := valid()
	bad.Severity = "deadly"
	requireStatus(t, svc.Create(&bad), http.StatusBadRequest)
	bad = valid()
	bad.AllergyType = "pollen"
	requireStatus(t, svc.Create(&bad), http.StatusBadRequest)
	bad = valid()
	bad.PetID = 99
	requireStatus(t, svc.Create(&bad), http.StatusBadRequest)

	a := valid()
	requireNoErr(t, svc.Create(&a))

	got, err := svc.SetActive(a.AllergyID, false)
	requireNoErr(t, err)
	if got.IsActive || allergies.rows[a.AllergyID].IsActive {
		t.Fatal("allergy should be inactive")
	}
	got, err = svc.SetActive(a.AllergyID, true)
	requireNoErr(t, err)
	if !got.IsActive {
		t.Fatal("allergy should be active again")
	}
	_, err = svc.SetActive(99, true)
	requireStatus(t, err, http.StatusNotFound)

	_, err = svc.FindBySeverity("deadly")
	requireStatus(t, err, http.StatusBadRequest)
	_, err = svc.FindBySeverity(domain.AllergySeverityFatal)
	requireNoErr(t, err)
	_, err = svc.FindByPetID(99)
	requireStatus(t, err, http.StatusNotFound)
}
