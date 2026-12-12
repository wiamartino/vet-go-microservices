// Package e2e drives the whole microservices system through the API
// gateway: every service, and the calls services make to each other.
//
// It needs a running stack and is skipped otherwise. Point it at one with
// E2E_GATEWAY_URL (e.g. http://localhost:8080 for docker compose), or let
// run_local.sh start every service as a local process and run it.
package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

type api struct {
	t     *testing.T
	base  string
	token string
}

// result is a decoded response. Services wrap payloads as {"data": ...}.
type result struct {
	code int
	body map[string]interface{}
	raw  string
}

func (r result) data() map[string]interface{} {
	d, _ := r.body["data"].(map[string]interface{})
	return d
}

func (r result) list() []interface{} {
	l, _ := r.body["data"].([]interface{})
	return l
}

func (a *api) do(method, path string, body interface{}) result {
	a.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			a.t.Fatalf("marshal %s %s: %v", method, path, err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, a.base+path, reader)
	if err != nil {
		a.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	res := result{code: resp.StatusCode, raw: string(raw)}
	_ = json.Unmarshal(raw, &res.body)
	if path != "/health" {
		a.checkEnvelope(method, path, res)
	}
	return res
}

// checkEnvelope fails the test unless the response uses the envelope every
// service and the gateway share: 204 with no body, {"status": "success",
// "data": ...} for other successes, {"status": "error", "message": ...} for
// errors.
func (a *api) checkEnvelope(method, path string, res result) {
	a.t.Helper()
	switch {
	case res.code == http.StatusNoContent:
		if res.raw != "" {
			a.t.Fatalf("%s %s: 204 with a body: %s", method, path, res.raw)
		}
	case res.code < 300:
		if res.body["status"] != "success" {
			a.t.Fatalf("%s %s: %d without {\"status\": \"success\"}: %s", method, path, res.code, res.raw)
		}
	default:
		if res.body["status"] != "error" || res.body["message"] == nil {
			a.t.Fatalf("%s %s: %d without {\"status\": \"error\", \"message\"}: %s", method, path, res.code, res.raw)
		}
	}
}

// expect performs a request and fails the test unless it gets want.
func (a *api) expect(want int, method, path string, body interface{}) result {
	a.t.Helper()
	res := a.do(method, path, body)
	if res.code != want {
		a.t.Fatalf("%s %s: status %d, want %d; body: %s", method, path, res.code, want, res.raw)
	}
	return res
}

func id(t *testing.T, m map[string]interface{}, key string) uint {
	t.Helper()
	v, ok := m[key].(float64)
	if !ok || v <= 0 {
		t.Fatalf("expected positive %q in %v", key, m)
	}
	return uint(v)
}

func field(m map[string]interface{}, key string) string {
	return fmt.Sprint(m[key])
}

func containsID(items []interface{}, key string, want uint) bool {
	for _, it := range items {
		if m, ok := it.(map[string]interface{}); ok && m[key] == float64(want) {
			return true
		}
	}
	return false
}

// adminEmail and adminPassword are the bootstrap admin auth-service creates
// at start-up (ADMIN_EMAIL, ADMIN_PASSWORD); the defaults match run_local.sh.
func adminEmail() string    { return envOr("ADMIN_EMAIL", "admin@e2e.test") }
func adminPassword() string { return envOr("ADMIN_PASSWORD", "e2e-admin-password") }

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loginAs logs in, checks the account's role and returns its token.
func loginAs(t *testing.T, a *api, email, password, role string) string {
	t.Helper()
	saved := a.token
	a.token = ""
	login := a.expect(http.StatusOK, "POST", "/api/v1/auth/login", map[string]string{"email": email, "password": password})
	a.token = saved
	if got := field(login.data(), "role"); got != role {
		t.Fatalf("%s logged in with role %q, want %q", email, got, role)
	}
	return field(login.data(), "token")
}

func gatewayURL(t *testing.T) string {
	base := os.Getenv("E2E_GATEWAY_URL")
	if base == "" {
		t.Skip("E2E_GATEWAY_URL not set; run services/e2e/run_local.sh or point it at a running stack")
	}
	return base
}

func TestClinicWorkflowThroughGateway(t *testing.T) {
	a := &api{t: t, base: gatewayURL(t)}
	run := fmt.Sprint(time.Now().UnixNano()) // unique emails, so reruns don't collide
	day := func(n int) string { return time.Now().UTC().AddDate(0, 0, n).Format(time.RFC3339) }

	// Auth service: staff accounts are created by the bootstrap admin; there
	// is no public sign-up.
	a.expect(http.StatusOK, "GET", "/health", nil)
	a.expect(http.StatusUnauthorized, "GET", "/api/v1/clients", nil)
	a.expect(http.StatusNotFound, "POST", "/api/v1/auth/register", map[string]string{
		"email": "walk-in-" + run + "@example.com", "password": "password123", "name": "Walk In",
	})
	a.expect(http.StatusUnauthorized, "POST", "/api/v1/auth/login", map[string]string{"email": adminEmail(), "password": "wrong-password"})
	a.token = loginAs(t, a, adminEmail(), adminPassword(), "admin")

	// Client service: clients, pets, allergies
	client := a.expect(http.StatusCreated, "POST", "/api/v1/clients", map[string]string{
		"first_name": "Ana", "last_name": "Lopez", "address": "12 Main Street",
		"phone": "5551234567", "email": "ana-" + run + "@example.com",
	}).data()
	clientID := id(t, client, "client_id")
	a.expect(http.StatusConflict, "POST", "/api/v1/clients", map[string]string{
		"first_name": "Dup", "last_name": "Lopez", "address": "12 Main Street",
		"phone": "5551234567", "email": "ana-" + run + "@example.com",
	})

	pet := a.expect(http.StatusCreated, "POST", "/api/v1/pets", map[string]interface{}{
		"name": "Rex", "species": "Dog", "breed": "Beagle", "client_id": clientID,
	}).data()
	petID := id(t, pet, "pet_id")
	a.expect(http.StatusBadRequest, "POST", "/api/v1/pets", map[string]interface{}{
		"name": "Ghost", "species": "Cat", "client_id": 999999,
	})
	if pets := a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/clients/%d/pets", clientID), nil).list(); !containsID(pets, "pet_id", petID) {
		t.Fatalf("client's pets %v missing pet %d", pets, petID)
	}

	allergy := a.expect(http.StatusCreated, "POST", "/api/v1/allergies", map[string]interface{}{
		"pet_id": petID, "allergen": "Chicken", "allergy_type": "food", "severity": "severe",
	}).data()
	allergyID := id(t, allergy, "allergy_id")
	a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/allergies/%d", allergyID), nil)
	if l := a.expect(http.StatusOK, "GET", "/api/v1/allergies/severity?severity=severe", nil).list(); !containsID(l, "allergy_id", allergyID) {
		t.Fatalf("severity filter missed allergy %d", allergyID)
	}
	a.expect(http.StatusBadRequest, "GET", "/api/v1/allergies/severity?severity=deadly", nil)
	a.expect(http.StatusOK, "PATCH", fmt.Sprintf("/api/v1/allergies/%d/deactivate", allergyID), nil)
	if l := a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/pets/%d/allergies/active", petID), nil).list(); len(l) != 0 {
		t.Fatalf("deactivated allergy still listed as active: %v", l)
	}
	a.expect(http.StatusOK, "PATCH", fmt.Sprintf("/api/v1/allergies/%d/reactivate", allergyID), nil)
	if l := a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/pets/%d/allergies/active", petID), nil).list(); !containsID(l, "allergy_id", allergyID) {
		t.Fatalf("reactivated allergy not listed as active: %v", l)
	}

	// Appointment service: veterinarians and appointments (checks the pet
	// in client-service, forwarding the caller's token)
	vet := a.expect(http.StatusCreated, "POST", "/api/v1/veterinarians", map[string]interface{}{
		"name": "Dr. Smith", "email": "smith-" + run + "@vet.example.com",
		"license_number": "LIC-" + run, "specialty": "Surgery",
	}).data()
	vetID := id(t, vet, "id")
	a.expect(http.StatusConflict, "POST", "/api/v1/veterinarians", map[string]interface{}{
		"name": "Dr. Clone", "email": "smith-" + run + "@vet.example.com", "license_number": "LIC-other-" + run,
	})

	appt := a.expect(http.StatusCreated, "POST", "/api/v1/appointments", map[string]interface{}{
		"pet_id": petID, "client_id": clientID, "veterinarian_id": vetID,
		"appointment_date": day(3), "reason": "Annual checkup",
	}).data()
	apptID := id(t, appt, "id")
	if field(appt, "status") != "scheduled" {
		t.Fatalf("new appointment status = %v", appt["status"])
	}
	a.expect(http.StatusBadRequest, "POST", "/api/v1/appointments", map[string]interface{}{
		"pet_id": 999999, "client_id": clientID, "veterinarian_id": vetID,
		"appointment_date": day(3), "reason": "Annual checkup",
	})
	if l := a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/pets/%d/appointments", petID), nil).list(); !containsID(l, "id", apptID) {
		t.Fatalf("pet's appointments missing %d", apptID)
	}
	a.expect(http.StatusOK, "PATCH", fmt.Sprintf("/api/v1/appointments/%d/status", apptID), map[string]string{"status": "completed"})
	a.expect(http.StatusConflict, "PATCH", fmt.Sprintf("/api/v1/appointments/%d/status", apptID), map[string]string{"status": "scheduled"})
	a.expect(http.StatusConflict, "DELETE", fmt.Sprintf("/api/v1/veterinarians/%d", vetID), nil)

	// Medical service: records and their treatments and medications
	record := a.expect(http.StatusCreated, "POST", "/api/v1/medical-records", map[string]interface{}{
		"pet_id": petID, "appointment_id": apptID, "date": day(0), "chief_complaint": "Limping on left leg",
		"diagnosis": "Sprain", "weight": 12.5,
	}).data()
	recordID := id(t, record, "id")
	a.expect(http.StatusBadRequest, "POST", "/api/v1/medical-records", map[string]interface{}{
		"pet_id": 999999, "date": day(0), "chief_complaint": "Unknown pet",
	})

	treatment := a.expect(http.StatusCreated, "POST", "/api/v1/treatments", map[string]interface{}{
		"medical_record_id": recordID, "name": "Cold compress", "date": day(0), "cost": 25,
	}).data()
	treatmentID := id(t, treatment, "id")
	a.expect(http.StatusOK, "PUT", fmt.Sprintf("/api/v1/treatments/%d", treatmentID), map[string]interface{}{
		"medical_record_id": recordID, "name": "Cold compress, twice daily", "date": day(0), "cost": 30,
	})
	if got := a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/treatments/%d", treatmentID), nil).data(); field(got, "name") != "Cold compress, twice daily" {
		t.Fatalf("treatment update not saved: %v", got)
	}
	a.expect(http.StatusBadRequest, "POST", "/api/v1/treatments", map[string]interface{}{
		"medical_record_id": 999999, "name": "Orphan", "date": day(0),
	})

	a.expect(http.StatusCreated, "POST", "/api/v1/medications", map[string]interface{}{
		"medical_record_id": recordID, "name": "Carprofen", "dosage": "25mg", "frequency": "twice daily",
		"start_date": day(0), "end_date": day(7),
	})
	a.expect(http.StatusBadRequest, "POST", "/api/v1/medications", map[string]interface{}{
		"medical_record_id": recordID, "name": "Carprofen", "dosage": "25mg", "frequency": "twice daily",
		"start_date": day(7), "end_date": day(0),
	})

	// Vaccinations: scheduling, due lists, completion
	vacc := a.expect(http.StatusCreated, "POST", "/api/v1/vaccinations", map[string]interface{}{
		"pet_id": petID, "vaccine_name": "Rabies", "next_due_date": day(5), "status": "completed",
	}).data()
	vaccID := id(t, vacc, "id")
	if field(vacc, "status") != "scheduled" {
		t.Fatalf("new vaccination status = %v, want scheduled", vacc["status"])
	}
	if l := a.expect(http.StatusOK, "GET", "/api/v1/vaccinations/due?days=30", nil).list(); !containsID(l, "id", vaccID) {
		t.Fatalf("vaccination due in 5 days missing from due list")
	}
	if l := a.expect(http.StatusOK, "GET", "/api/v1/vaccinations/overdue", nil).list(); containsID(l, "id", vaccID) {
		t.Fatalf("vaccination due in 5 days listed as overdue")
	}
	a.expect(http.StatusBadRequest, "PATCH", fmt.Sprintf("/api/v1/vaccinations/%d/complete", vaccID), map[string]interface{}{"veterinarian_id": 999999})
	done := a.expect(http.StatusOK, "PATCH", fmt.Sprintf("/api/v1/vaccinations/%d/complete", vaccID), map[string]interface{}{
		"veterinarian_id": vetID, "side_effects": "none",
	}).data()
	if field(done, "status") != "completed" || done["date_administered"] == nil {
		t.Fatalf("completed vaccination: %v", done)
	}
	a.expect(http.StatusConflict, "PATCH", fmt.Sprintf("/api/v1/vaccinations/%d/complete", vaccID), map[string]interface{}{"veterinarian_id": vetID})
	if l := a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/pets/%d/vaccinations", petID), nil).list(); !containsID(l, "id", vaccID) {
		t.Fatalf("pet's vaccinations missing %d", vaccID)
	}

	// Surgeries: scheduling and the start/complete/cancel workflow
	surgery := a.expect(http.StatusCreated, "POST", "/api/v1/surgeries", map[string]interface{}{
		"pet_id": petID, "veterinarian_id": vetID, "medical_record_id": recordID,
		"name": "Ligament repair", "type": "orthopedic", "surgery_date": day(2),
	}).data()
	surgeryID := id(t, surgery, "id")
	a.expect(http.StatusBadRequest, "POST", "/api/v1/surgeries", map[string]interface{}{
		"pet_id": petID, "veterinarian_id": 999999, "name": "No vet", "surgery_date": day(2),
	})
	scheduledPath := fmt.Sprintf("/api/v1/surgeries/scheduled?start_date=%s&end_date=%s",
		time.Now().UTC().Format("2006-01-02"), time.Now().UTC().AddDate(0, 0, 2).Format("2006-01-02"))
	if l := a.expect(http.StatusOK, "GET", scheduledPath, nil).list(); !containsID(l, "id", surgeryID) {
		t.Fatalf("surgery missing from scheduled range")
	}
	a.expect(http.StatusNotFound, "PATCH", fmt.Sprintf("/api/v1/surgeries/%d/start", surgeryID+1000000), nil)
	a.expect(http.StatusOK, "PATCH", fmt.Sprintf("/api/v1/surgeries/%d/start", surgeryID), nil)
	if l := a.expect(http.StatusOK, "GET", "/api/v1/surgeries/status?status=in_progress", nil).list(); !containsID(l, "id", surgeryID) {
		t.Fatalf("surgery missing from in_progress list")
	}
	completed := a.expect(http.StatusOK, "PATCH", fmt.Sprintf("/api/v1/surgeries/%d/complete", surgeryID), map[string]string{"post_op_care": "Crate rest"}).data()
	if field(completed, "status") != "completed" || completed["actual_date"] == nil {
		t.Fatalf("completed surgery: %v", completed)
	}
	a.expect(http.StatusConflict, "PATCH", fmt.Sprintf("/api/v1/surgeries/%d/cancel", surgeryID), nil)

	// The record shows its children
	full := a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/medical-records/%d", recordID), nil).data()
	for _, key := range []string{"treatments", "medications", "surgeries"} {
		if items, _ := full[key].([]interface{}); len(items) != 1 {
			t.Fatalf("record %s = %v, want one", key, full[key])
		}
	}

	// Billing service: invoice and payment (checks client and pet in client-service)
	invoice := a.expect(http.StatusCreated, "POST", "/api/v1/invoices", map[string]interface{}{
		"client_id": clientID, "pet_id": petID, "issue_date": day(0), "due_date": day(30),
		"items": []map[string]interface{}{
			{"description": "Ligament repair", "item_type": "surgery", "quantity": 1, "unit_price": 450},
			{"description": "Carprofen", "item_type": "medication", "quantity": 2, "unit_price": 12.5},
		},
	}).data()
	invoiceID := id(t, invoice, "id")
	if invoice["total_amount"] != 475.0 {
		t.Fatalf("invoice total = %v, want 475", invoice["total_amount"])
	}
	a.expect(http.StatusCreated, "POST", "/api/v1/payments", map[string]interface{}{
		"invoice_id": invoiceID, "payment_date": day(0), "amount": 475, "payment_method": "credit_card",
	})
	if paid := a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/invoices/%d", invoiceID), nil).data(); field(paid, "status") != "paid" {
		t.Fatalf("invoice after full payment: status %v", paid["status"])
	}

	// Cancelling returns the invoice; an invoice without payments is deleted
	// with 204, like every other resource.
	extraID := id(t, a.expect(http.StatusCreated, "POST", "/api/v1/invoices", map[string]interface{}{
		"client_id": clientID, "pet_id": petID, "issue_date": day(0), "due_date": day(30),
		"items": []map[string]interface{}{{"description": "Nail trim", "item_type": "other", "quantity": 1, "unit_price": 15}},
	}).data(), "id")
	if cancelled := a.expect(http.StatusOK, "PATCH", fmt.Sprintf("/api/v1/invoices/%d/cancel", extraID), nil).data(); field(cancelled, "status") != "cancelled" {
		t.Fatalf("cancel returned %v", cancelled)
	}
	a.expect(http.StatusNoContent, "DELETE", fmt.Sprintf("/api/v1/invoices/%d", extraID), nil)
	a.expect(http.StatusNotFound, "GET", fmt.Sprintf("/api/v1/invoices/%d", extraID), nil)
	a.expect(http.StatusNotFound, "GET", "/api/v1/payments/999999", nil)
	a.expect(http.StatusNotFound, "GET", "/api/v1/no-such-route", nil)

	// Deletion rules
	a.expect(http.StatusConflict, "DELETE", fmt.Sprintf("/api/v1/clients/%d", clientID), nil)
	a.expect(http.StatusNoContent, "DELETE", fmt.Sprintf("/api/v1/medical-records/%d", recordID), nil)
	a.expect(http.StatusNotFound, "GET", fmt.Sprintf("/api/v1/treatments/%d", treatmentID), nil)
	if s := a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/surgeries/%d", surgeryID), nil).data(); s["medical_record_id"] != nil {
		t.Fatalf("surgery should survive record deletion, unlinked: %v", s)
	}

	// Deleting a pet: refused while billing holds payments for it.
	a.expect(http.StatusConflict, "DELETE", fmt.Sprintf("/api/v1/pets/%d", petID), nil)

	// A second pet with data in every service, and an unpaid invoice...
	pet2ID := id(t, a.expect(http.StatusCreated, "POST", "/api/v1/pets", map[string]interface{}{
		"name": "Milo", "species": "Cat", "client_id": clientID,
	}).data(), "pet_id")
	allergy2ID := id(t, a.expect(http.StatusCreated, "POST", "/api/v1/allergies", map[string]interface{}{
		"pet_id": pet2ID, "allergen": "Pollen", "allergy_type": "environment", "severity": "mild",
	}).data(), "allergy_id")
	appt2ID := id(t, a.expect(http.StatusCreated, "POST", "/api/v1/appointments", map[string]interface{}{
		"pet_id": pet2ID, "client_id": clientID, "veterinarian_id": vetID,
		"appointment_date": day(4), "reason": "Vaccination",
	}).data(), "id")
	record2ID := id(t, a.expect(http.StatusCreated, "POST", "/api/v1/medical-records", map[string]interface{}{
		"pet_id": pet2ID, "date": day(0), "chief_complaint": "Sneezing",
	}).data(), "id")
	treatment2ID := id(t, a.expect(http.StatusCreated, "POST", "/api/v1/treatments", map[string]interface{}{
		"medical_record_id": record2ID, "name": "Saline rinse", "date": day(0),
	}).data(), "id")
	vacc2ID := id(t, a.expect(http.StatusCreated, "POST", "/api/v1/vaccinations", map[string]interface{}{
		"pet_id": pet2ID, "vaccine_name": "FVRCP", "next_due_date": day(10),
	}).data(), "id")
	surgery2ID := id(t, a.expect(http.StatusCreated, "POST", "/api/v1/surgeries", map[string]interface{}{
		"pet_id": pet2ID, "veterinarian_id": vetID, "name": "Dental cleaning", "type": "dental", "surgery_date": day(6),
	}).data(), "id")
	invoice2ID := id(t, a.expect(http.StatusCreated, "POST", "/api/v1/invoices", map[string]interface{}{
		"client_id": clientID, "pet_id": pet2ID, "issue_date": day(0), "due_date": day(30),
		"items": []map[string]interface{}{{"description": "Consultation", "item_type": "consultation", "quantity": 1, "unit_price": 40}},
	}).data(), "id")

	// ...is deleted, and a pet.deleted event makes every service delete
	// what it holds for it.
	a.expect(http.StatusNoContent, "DELETE", fmt.Sprintf("/api/v1/pets/%d", pet2ID), nil)
	a.expect(http.StatusNotFound, "GET", fmt.Sprintf("/api/v1/pets/%d", pet2ID), nil)
	a.expect(http.StatusNotFound, "GET", fmt.Sprintf("/api/v1/allergies/%d", allergy2ID), nil)
	gone := []string{
		fmt.Sprintf("/api/v1/appointments/%d", appt2ID),
		fmt.Sprintf("/api/v1/medical-records/%d", record2ID),
		fmt.Sprintf("/api/v1/treatments/%d", treatment2ID),
		fmt.Sprintf("/api/v1/vaccinations/%d", vacc2ID),
		fmt.Sprintf("/api/v1/surgeries/%d", surgery2ID),
		fmt.Sprintf("/api/v1/invoices/%d", invoice2ID),
	}
	deadline := time.Now().Add(20 * time.Second)
	for _, path := range gone {
		for {
			res := a.do("GET", path, nil)
			if res.code == http.StatusNotFound {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("GET %s after deleting the pet: status %d, want 404; body: %s", path, res.code, res.raw)
			}
			time.Sleep(200 * time.Millisecond)
		}
	}

	// The first pet's data is untouched.
	a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/appointments/%d", apptID), nil)
	a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/vaccinations/%d", vaccID), nil)
	a.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/invoices/%d", invoiceID), nil)
}
