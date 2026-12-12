package e2e

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// TestStaffRolesThroughGateway checks who may do what: the admin manages
// accounts and is the only one who deletes; veterinarians write medical
// history but not billing or client records; receptionists write clients,
// pets, appointments and billing but not medical history.
func TestStaffRolesThroughGateway(t *testing.T) {
	a := &api{t: t, base: gatewayURL(t)}
	run := fmt.Sprint(time.Now().UnixNano())
	day := func(n int) string { return time.Now().UTC().AddDate(0, 0, n).Format(time.RFC3339) }
	admin := loginAs(t, a, adminEmail(), adminPassword(), "admin")
	as := func(token string) *api { return &api{t: t, base: a.base, token: token} }
	asAdmin := as(admin)

	// Account management: admin only.
	staff := func(name, role string) (uint, string) {
		email := name + "-" + run + "@clinic.test"
		body := map[string]string{"email": email, "password": "password123", "name": "Staff " + name}
		if role != "" {
			body["role"] = role
		}
		u := asAdmin.expect(http.StatusCreated, "POST", "/api/v1/users", body).data()
		if _, leaked := u["password"]; leaked {
			t.Fatalf("account response exposes the password hash: %v", u)
		}
		return id(t, u, "id"), email
	}
	recepID, recepEmail := staff("recep", "") // no role: receptionist
	vetID, vetEmail := staff("vet", "veterinarian")
	asAdmin.expect(http.StatusConflict, "POST", "/api/v1/users", map[string]string{
		"email": recepEmail, "password": "password123", "name": "Duplicate",
	})
	asAdmin.expect(http.StatusBadRequest, "POST", "/api/v1/users", map[string]string{
		"email": "svc-" + run + "@clinic.test", "password": "password123", "name": "Not Staff", "role": "service",
	})
	recep := as(loginAs(t, a, recepEmail, "password123", "receptionist"))
	vet := as(loginAs(t, a, vetEmail, "password123", "veterinarian"))

	a.expect(http.StatusUnauthorized, "GET", "/api/v1/users", nil)
	recep.expect(http.StatusForbidden, "GET", "/api/v1/users", nil)
	vet.expect(http.StatusForbidden, "POST", "/api/v1/users", map[string]string{
		"email": "x-" + run + "@clinic.test", "password": "password123", "name": "Self Made", "role": "admin",
	})
	if !containsID(asAdmin.expect(http.StatusOK, "GET", "/api/v1/users", nil).list(), "id", vetID) {
		t.Fatal("new veterinarian missing from the account list")
	}

	// Receptionist: front desk and billing, reads everything.
	clientID := id(t, recep.expect(http.StatusCreated, "POST", "/api/v1/clients", map[string]string{
		"first_name": "Rosa", "last_name": "Diaz", "address": "3 Elm Road",
		"phone": "5559876543", "email": "rosa-" + run + "@example.com",
	}).data(), "client_id")
	petID := id(t, recep.expect(http.StatusCreated, "POST", "/api/v1/pets", map[string]interface{}{
		"name": "Milo", "species": "Cat", "client_id": clientID,
	}).data(), "pet_id")
	vetProfileID := id(t, asAdmin.expect(http.StatusCreated, "POST", "/api/v1/veterinarians", map[string]interface{}{
		"name": "Dr. Role", "email": "role-" + run + "@vet.example.com", "license_number": "ROLE-" + run,
	}).data(), "id")
	apptID := id(t, recep.expect(http.StatusCreated, "POST", "/api/v1/appointments", map[string]interface{}{
		"pet_id": petID, "client_id": clientID, "veterinarian_id": vetProfileID,
		"appointment_date": day(2), "reason": "Vaccination",
	}).data(), "id")
	invoiceID := id(t, recep.expect(http.StatusCreated, "POST", "/api/v1/invoices", map[string]interface{}{
		"client_id": clientID, "pet_id": petID, "issue_date": day(0), "due_date": day(30),
		"items": []map[string]interface{}{{"description": "Exam", "item_type": "consultation", "quantity": 1, "unit_price": 40}},
	}).data(), "id")
	recep.expect(http.StatusForbidden, "POST", "/api/v1/medical-records", map[string]interface{}{
		"pet_id": petID, "date": day(0), "chief_complaint": "Sneezing",
	})
	recep.expect(http.StatusForbidden, "POST", "/api/v1/veterinarians", map[string]interface{}{
		"name": "Dr. Fake", "email": "fake-" + run + "@vet.example.com",
	})
	recep.expect(http.StatusForbidden, "DELETE", fmt.Sprintf("/api/v1/pets/%d", petID), nil)
	recep.expect(http.StatusForbidden, "DELETE", fmt.Sprintf("/api/v1/invoices/%d", invoiceID), nil)

	// Veterinarian: medical history, appointments, allergies; reads billing.
	recordID := id(t, vet.expect(http.StatusCreated, "POST", "/api/v1/medical-records", map[string]interface{}{
		"pet_id": petID, "appointment_id": apptID, "date": day(0), "chief_complaint": "Sneezing",
	}).data(), "id")
	vet.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/medical-records/%d", recordID), nil)
	recep.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/medical-records/%d", recordID), nil)
	vet.expect(http.StatusCreated, "POST", "/api/v1/allergies", map[string]interface{}{
		"pet_id": petID, "allergen": "Pollen", "allergy_type": "environment", "severity": "mild",
	})
	vet.expect(http.StatusOK, "PATCH", fmt.Sprintf("/api/v1/appointments/%d/status", apptID), map[string]string{"status": "confirmed"})
	vet.expect(http.StatusOK, "GET", fmt.Sprintf("/api/v1/invoices/%d", invoiceID), nil)
	vet.expect(http.StatusForbidden, "POST", "/api/v1/payments", map[string]interface{}{
		"invoice_id": invoiceID, "amount": 40, "payment_method": "cash",
	})
	vet.expect(http.StatusForbidden, "POST", "/api/v1/clients", map[string]string{
		"first_name": "No", "last_name": "Access", "address": "1 Way", "phone": "5550000000",
		"email": "no-" + run + "@example.com",
	})
	vet.expect(http.StatusForbidden, "DELETE", fmt.Sprintf("/api/v1/medical-records/%d", recordID), nil)

	// A role change applies from the next token; old tokens keep the old role.
	asAdmin.expect(http.StatusOK, "PATCH", fmt.Sprintf("/api/v1/users/%d/role", recepID), map[string]string{"role": "veterinarian"})
	recep.expect(http.StatusForbidden, "POST", "/api/v1/medical-records", map[string]interface{}{
		"pet_id": petID, "date": day(0), "chief_complaint": "Still old token",
	})
	refreshed := recep.expect(http.StatusOK, "POST", "/api/v1/auth/refresh", nil).data()
	if field(refreshed, "role") != "veterinarian" {
		t.Fatalf("refresh returned role %q, want veterinarian", field(refreshed, "role"))
	}
	as(field(refreshed, "token")).expect(http.StatusCreated, "POST", "/api/v1/medical-records", map[string]interface{}{
		"pet_id": petID, "date": day(0), "chief_complaint": "New token",
	})
	asAdmin.expect(http.StatusBadRequest, "PATCH", fmt.Sprintf("/api/v1/users/%d/role", recepID), map[string]string{"role": "user"})

	// The admin can't remove itself; deleted accounts can't refresh.
	me := loginData(t, a, adminEmail(), adminPassword())
	asAdmin.expect(http.StatusConflict, "DELETE", fmt.Sprintf("/api/v1/users/%d", id(t, me, "user_id")), nil)
	asAdmin.expect(http.StatusNoContent, "DELETE", fmt.Sprintf("/api/v1/users/%d", vetID), nil)
	vet.expect(http.StatusUnauthorized, "POST", "/api/v1/auth/refresh", nil)
	asAdmin.expect(http.StatusNotFound, "GET", fmt.Sprintf("/api/v1/users/%d", vetID), nil)
	asAdmin.expect(http.StatusNoContent, "DELETE", fmt.Sprintf("/api/v1/users/%d", recepID), nil)

	// Deleting is the admin's job.
	asAdmin.expect(http.StatusNoContent, "DELETE", fmt.Sprintf("/api/v1/invoices/%d", invoiceID), nil)
}

func loginData(t *testing.T, a *api, email, password string) map[string]interface{} {
	t.Helper()
	anon := &api{t: t, base: a.base}
	return anon.expect(http.StatusOK, "POST", "/api/v1/auth/login", map[string]string{"email": email, "password": password}).data()
}
