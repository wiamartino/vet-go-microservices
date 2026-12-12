package application

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/vet-go/client-service/domain"
	"github.com/vet-go/shared/events"
)

type fakeBilling struct {
	paid       bool
	err        error
	authHeader string
}

func (f *fakeBilling) HasPayments(petID uint, authHeader string) (bool, error) {
	f.authHeader = authHeader
	return f.paid, f.err
}

type fakePublisher struct {
	subscribers []string
	notified    int
}

func (f *fakePublisher) Messages(e events.Event) ([]domain.OutboxMessage, error) {
	payload, _ := json.Marshal(e)
	var out []domain.OutboxMessage
	for _, s := range f.subscribers {
		out = append(out, domain.OutboxMessage{EventID: e.ID, EventType: e.Type, Payload: string(payload), Subscriber: s})
	}
	return out, nil
}
func (f *fakePublisher) Notify() { f.notified++ }

func TestDeletingPetPublishesPetDeletedToEverySubscriber(t *testing.T) {
	clients, pets, _ := fixture()
	billing := &fakeBilling{}
	pub := &fakePublisher{subscribers: []string{"appointment-service", "billing-service", "medical-service"}}
	svc := NewPetService(pets, clients, billing, pub)

	requireNoErr(t, svc.Delete(1, "Bearer caller"))

	if _, ok := pets.rows[1]; ok {
		t.Fatal("pet was not deleted")
	}
	if billing.authHeader != "Bearer caller" {
		t.Fatalf("billing check got auth %q, want the caller's", billing.authHeader)
	}
	if len(pets.outbox) != 3 {
		t.Fatalf("stored %d outbox messages with the delete, want 3", len(pets.outbox))
	}
	var event events.Event
	requireNoErr(t, json.Unmarshal([]byte(pets.outbox[0].Payload), &event))
	if event.Type != events.PetDeleted || event.PetID != 1 || event.ID == "" {
		t.Fatalf("unexpected event: %+v", event)
	}
	if pub.notified != 1 {
		t.Fatalf("dispatcher notified %d times, want 1", pub.notified)
	}
}

func TestPetWithPaymentsCannotBeDeleted(t *testing.T) {
	clients, pets, _ := fixture()
	pub := &fakePublisher{subscribers: []string{"billing-service"}}
	svc := NewPetService(pets, clients, &fakeBilling{paid: true}, pub)

	requireStatus(t, svc.Delete(1, ""), http.StatusConflict)
	if _, ok := pets.rows[1]; !ok || pets.outbox != nil || pub.notified != 0 {
		t.Fatal("pet with payments was deleted or an event was published")
	}
}

func TestPetIsKeptWhenBillingCantBeAsked(t *testing.T) {
	clients, pets, _ := fixture()
	svc := NewPetService(pets, clients, &fakeBilling{err: badGateway("billing down")}, &fakePublisher{})

	requireStatus(t, svc.Delete(1, ""), http.StatusBadGateway)
	if _, ok := pets.rows[1]; !ok {
		t.Fatal("pet was deleted without asking billing")
	}
}

func TestHTTPBillingDetectsPayments(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		paid   bool
		errSt  int
	}{
		{"no invoices", 200, `{"status":"success","data":[]}`, false, 0},
		{"unpaid invoices", 200, `{"status":"success","data":[{"paid_amount":0,"payments":[]},{"paid_amount":0}]}`, false, 0},
		{"partly paid", 200, `{"status":"success","data":[{"paid_amount":0},{"paid_amount":10,"payments":[{"id":1}]}]}`, true, 0},
		{"payment recorded", 200, `{"status":"success","data":[{"payments":[{"id":1}]}]}`, true, 0},
		{"billing error", 500, `{"status":"error","code":"ERROR","message":"boom"}`, false, http.StatusBadGateway},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/pets/7/invoices" || r.Header.Get("Authorization") != "Bearer x" {
					t.Errorf("unexpected request %s auth %q", r.URL.Path, r.Header.Get("Authorization"))
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()

			paid, err := NewHTTPBilling(srv.URL).HasPayments(7, "Bearer x")
			if tc.errSt != 0 {
				requireStatus(t, err, tc.errSt)
				return
			}
			requireNoErr(t, err)
			if paid != tc.paid {
				t.Fatalf("paid = %v, want %v", paid, tc.paid)
			}
		})
	}

	_, err := NewHTTPBilling("http://127.0.0.1:1").HasPayments(7, "")
	requireStatus(t, err, http.StatusBadGateway)
}

// memOutbox is an in-memory domain.OutboxRepository.
type memOutbox struct {
	mu   sync.Mutex
	msgs []domain.OutboxMessage
}

func (m *memOutbox) ProcessNext(deliver func(domain.OutboxMessage) error, retryAfter func(int) time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for i := range m.msgs {
		msg := &m.msgs[i]
		if msg.DeliveredAt != nil || msg.NextAttemptAt.After(now) {
			continue
		}
		err := deliver(*msg)
		msg.Attempts++
		if err != nil {
			msg.LastError = err.Error()
			msg.NextAttemptAt = now.Add(retryAfter(msg.Attempts))
		} else {
			msg.DeliveredAt = &now
		}
		return true, nil
	}
	return false, nil
}

func TestDispatcherDeliversAndRetriesUntilAcknowledged(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", "dispatcher-test-secret")

	var mu sync.Mutex
	received := map[string][]events.Event{}
	medicalUp := false
	handler := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != events.Path || r.Header.Get("Authorization") == "" {
				t.Errorf("%s: unexpected request %s", name, r.URL.Path)
			}
			mu.Lock()
			defer mu.Unlock()
			if name == "medical-service" && !medicalUp {
				http.Error(w, "down", http.StatusServiceUnavailable)
				return
			}
			var e events.Event
			_ = json.NewDecoder(r.Body).Decode(&e)
			received[name] = append(received[name], e)
			w.WriteHeader(http.StatusNoContent)
		}
	}
	appointments := httptest.NewServer(handler("appointment-service"))
	defer appointments.Close()
	medical := httptest.NewServer(handler("medical-service"))
	defer medical.Close()

	repo := &memOutbox{}
	d := NewOutboxDispatcher(repo, map[string]string{
		"appointment-service": appointments.URL,
		"medical-service":     medical.URL,
	})
	event := events.New(events.PetDeleted)
	event.PetID = 5
	msgs, err := d.Messages(event)
	requireNoErr(t, err)
	repo.msgs = msgs

	n, err := d.DispatchDue()
	requireNoErr(t, err)
	if n != 2 || len(received["appointment-service"]) != 1 || len(received["medical-service"]) != 0 {
		t.Fatalf("first round: tried %d, received %v", n, received)
	}
	failed := repo.msgs[1]
	if failed.Subscriber != "medical-service" || failed.DeliveredAt != nil || failed.LastError == "" {
		t.Fatalf("failed delivery not recorded: %+v", failed)
	}

	// Not due yet: nothing is retried immediately.
	n, _ = d.DispatchDue()
	if n != 0 {
		t.Fatalf("retried %d messages before their back-off", n)
	}

	// The subscriber comes back and the retry is due.
	mu.Lock()
	medicalUp = true
	mu.Unlock()
	repo.msgs[1].NextAttemptAt = time.Now()
	n, err = d.DispatchDue()
	requireNoErr(t, err)
	if n != 1 || len(received["medical-service"]) != 1 || received["medical-service"][0].PetID != 5 {
		t.Fatalf("retry: tried %d, received %v", n, received)
	}
	if len(received["appointment-service"]) != 1 {
		t.Fatal("a delivered message was sent again")
	}
}

func TestDispatcherFailsMessageForUnknownSubscriber(t *testing.T) {
	d := NewOutboxDispatcher(&memOutbox{}, map[string]string{})
	if err := d.post(domain.OutboxMessage{Subscriber: "gone-service"}); err == nil {
		t.Fatal("expected an error for a subscriber without URL")
	}
}

func TestRetryBackoffGrowsAndIsCapped(t *testing.T) {
	want := map[int]time.Duration{1: time.Second, 2: 2 * time.Second, 5: 16 * time.Second, 9: 256 * time.Second, 10: maxRetryDelay, 50: maxRetryDelay}
	for attempts, d := range want {
		if got := retryAfter(attempts); got != d {
			t.Errorf("retryAfter(%d) = %v, want %v", attempts, got, d)
		}
	}
}
