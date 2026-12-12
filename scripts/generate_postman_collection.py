"""Generates postman_collection.json for the vet-go API gateway.

Requests run top to bottom as one clinic workflow: the admin login stores the
token, and each create stores the new record's ID for the requests after it.
Set adminEmail and adminPassword to the ADMIN_EMAIL and ADMIN_PASSWORD
auth-service was started with (make test-postman passes them from .env).
Regenerate after changing routes: make postman
"""
import json
import re
import sys

def capture(var, key):
    # Test script: assert success and store data.<key> as a collection variable.
    return [
        "pm.test('status is 2xx', () => pm.expect(pm.response.code).to.be.within(200, 299));",
        "const body = pm.response.json();",
        "pm.test('body is {status: success, data}', () => pm.expect(body.status).to.eql('success'));",
        f"pm.collectionVariables.set('{var}', body.data.{key});",
    ]

def expect(code):
    tests = [f"pm.test('status is {code}', () => pm.response.to.have.status({code}));"]
    if code >= 400:
        # Every service (and the gateway) answers errors as {status: "error", code, message}.
        tests.append("pm.test('body is {status: error, message}', () => { const b = pm.response.json(); pm.expect(b.status).to.eql('error'); pm.expect(b.message).to.be.a('string'); });")
    return tests

def req(name, method, path, body=None, tests=None, auth=True, query=None, token=None):
    url_path = path.lstrip("/")
    item = {
        "name": name,
        "request": {
            "method": method,
            "header": [{"key": "Content-Type", "value": "application/json"}] if body is not None else [],
            "url": {
                "raw": "{{baseUrl}}/" + url_path + (("?" + "&".join(f"{k}={v}" for k, v in query)) if query else ""),
                "host": ["{{baseUrl}}"],
                "path": url_path.split("/"),
            },
        },
    }
    if query:
        item["request"]["url"]["query"] = [{"key": k, "value": v} for k, v in query]
    if body is not None:
        # ID placeholders must be JSON numbers, not strings: unquote them.
        raw = re.sub(r'"(\{\{\w+Id\}\})"', r"\1", json.dumps(body, indent=2))
        item["request"]["body"] = {"mode": "raw", "raw": raw, "options": {"raw": {"language": "json"}}}
    if not auth:
        item["request"]["auth"] = {"type": "noauth"}
    elif token:
        # Sent as another account than the admin, e.g. to show a 403.
        item["request"]["auth"] = {"type": "bearer", "bearer": [{"key": "token", "value": "{{" + token + "}}", "type": "string"}]}
    item["event"] = [{"listen": "test", "script": {"type": "text/javascript", "exec": tests or expect(200 if method != "DELETE" else 204)}}]
    return item

def folder(name, description, items):
    return {"name": name, "description": description, "item": items}

# Dates are computed in a pre-request script so the collection never goes stale.
prerequest = [
    "const day = n => new Date(Date.now() + n * 86400000);",
    "pm.collectionVariables.set('today', day(0).toISOString());",
    "pm.collectionVariables.set('tomorrow', day(1).toISOString());",
    "pm.collectionVariables.set('inThreeDays', day(3).toISOString());",
    "pm.collectionVariables.set('inFiveDays', day(5).toISOString());",
    "pm.collectionVariables.set('inAWeek', day(7).toISOString());",
    "pm.collectionVariables.set('inAMonth', day(30).toISOString());",
    "pm.collectionVariables.set('todayDate', day(0).toISOString().slice(0, 10));",
    "pm.collectionVariables.set('inAWeekDate', day(7).toISOString().slice(0, 10));",
    "if (!pm.collectionVariables.get('runId')) pm.collectionVariables.set('runId', String(Date.now()));",
]

auth = folder("Auth (auth-service)", "There is no public sign-up: auth-service creates the first admin from ADMIN_EMAIL and "
             "ADMIN_PASSWORD, and the admin creates the other staff accounts. Login stores the admin's token, used by every "
             "other request unless it says otherwise.", [
    req("Sign-up is closed", "POST", "/auth/register", {"email": "walk-in-{{runId}}@example.com", "password": "password123", "name": "Walk In"},
        tests=expect(404), auth=False),
    req("Login with a wrong password is refused", "POST", "/auth/login", {"email": "{{adminEmail}}", "password": "wrong-password"},
        tests=expect(401), auth=False),
    req("Login as admin", "POST", "/auth/login", {"email": "{{adminEmail}}", "password": "{{adminPassword}}"},
        tests=capture("token", "token") + ["pm.test('role is admin', () => pm.expect(body.data.role).to.eql('admin'));"], auth=False),
    req("Refresh token", "POST", "/auth/refresh"),
    req("Validate token", "GET", "/auth/validate"),
])

users = folder("Staff accounts (auth-service, admin only)", "Roles: admin (everything, including accounts and deletes), "
               "veterinarian (medical history, appointments, allergies) and receptionist (clients, pets, appointments, billing). "
               "Every role reads everything. A role change applies from the account's next login or token refresh.", [
    req("Create staff account", "POST", "/users", {"email": "staff-{{runId}}@example.com", "password": "password123",
        "name": "Front Desk", "role": "receptionist"}, tests=expect(201) + capture("staffId", "id")),
    req("Create account with an unknown role is refused", "POST", "/users", {"email": "bad-{{runId}}@example.com",
        "password": "password123", "name": "Bad Role", "role": "owner"}, tests=expect(400)),
    req("List staff accounts", "GET", "/users"),
    req("Get staff account", "GET", "/users/{{staffId}}"),
    req("Change role", "PATCH", "/users/{{staffId}}/role", {"role": "veterinarian"}),
    req("Login as the staff member", "POST", "/auth/login", {"email": "staff-{{runId}}@example.com", "password": "password123"},
        tests=capture("staffToken", "token") + ["pm.test('role is veterinarian', () => pm.expect(body.data.role).to.eql('veterinarian'));"],
        auth=False),
    req("Veterinarian can't create a client", "POST", "/clients", {"first_name": "No", "last_name": "Access",
        "address": "1 Way", "phone": "5550000000", "email": "no-{{runId}}@example.com"}, tests=expect(403), token="staffToken"),
    req("Veterinarian can't manage accounts", "GET", "/users", tests=expect(403), token="staffToken"),
    req("Delete staff account", "DELETE", "/users/{{staffId}}"),
])

clients = folder("Clients, pets, allergies (client-service)", "", [
    req("Create client", "POST", "/clients", {"first_name": "Ana", "last_name": "Lopez", "address": "12 Main Street",
        "phone": "5551234567", "email": "ana-{{runId}}@example.com"}, tests=capture("clientId", "client_id")),
    req("List clients", "GET", "/clients"),
    req("Get client", "GET", "/clients/{{clientId}}"),
    req("Update client", "PUT", "/clients/{{clientId}}", {"first_name": "Ana", "last_name": "Lopez", "address": "34 Oak Avenue",
        "phone": "5551234567", "email": "ana-{{runId}}@example.com"}),
    req("Create pet", "POST", "/pets", {"name": "Rex", "species": "Dog", "breed": "Beagle", "client_id": "{{clientId}}"},
        tests=capture("petId", "pet_id")),
    req("List pets", "GET", "/pets"),
    req("Get pet", "GET", "/pets/{{petId}}"),
    req("Update pet", "PUT", "/pets/{{petId}}", {"name": "Rex", "species": "Dog", "breed": "Beagle mix", "client_id": "{{clientId}}"}),
    req("Client's pets", "GET", "/clients/{{clientId}}/pets"),
    req("Create allergy", "POST", "/allergies", {"pet_id": "{{petId}}", "allergen": "Chicken", "allergy_type": "food",
        "severity": "severe", "reaction": "Itching"}, tests=capture("allergyId", "allergy_id")),
    req("List allergies", "GET", "/allergies"),
    req("Get allergy", "GET", "/allergies/{{allergyId}}"),
    req("Allergies by severity", "GET", "/allergies/severity", query=[("severity", "severe")]),
    req("Update allergy", "PUT", "/allergies/{{allergyId}}", {"pet_id": "{{petId}}", "allergen": "Chicken", "allergy_type": "food",
        "severity": "moderate", "reaction": "Mild itching"}),
    req("Deactivate allergy", "PATCH", "/allergies/{{allergyId}}/deactivate"),
    req("Reactivate allergy", "PATCH", "/allergies/{{allergyId}}/reactivate"),
    req("Pet's allergies", "GET", "/pets/{{petId}}/allergies"),
    req("Pet's active allergies", "GET", "/pets/{{petId}}/allergies/active"),
])

appointments = folder("Veterinarians and appointments (appointment-service)", "", [
    req("Create veterinarian", "POST", "/veterinarians", {"name": "Dr. Jane Wilson", "email": "wilson-{{runId}}@vet.example.com",
        "license_number": "LIC-{{runId}}", "specialty": "Surgery", "phone": "5550199"}, tests=capture("vetId", "id")),
    req("List veterinarians", "GET", "/veterinarians"),
    req("Active veterinarians", "GET", "/veterinarians/active"),
    req("Veterinarians by specialty", "GET", "/veterinarians/specialty", query=[("specialty", "Surgery")]),
    req("Get veterinarian", "GET", "/veterinarians/{{vetId}}"),
    req("Update veterinarian", "PUT", "/veterinarians/{{vetId}}", {"name": "Dr. Jane Wilson", "email": "wilson-{{runId}}@vet.example.com",
        "license_number": "LIC-{{runId}}", "specialty": "Orthopedic surgery", "phone": "5550199", "years_experience": 12}),
    req("Book appointment", "POST", "/appointments", {"pet_id": "{{petId}}", "client_id": "{{clientId}}", "veterinarian_id": "{{vetId}}",
        "appointment_date": "{{inThreeDays}}", "reason": "Annual checkup"}, tests=capture("appointmentId", "id")),
    req("List appointments", "GET", "/appointments"),
    req("Get appointment", "GET", "/appointments/{{appointmentId}}"),
    req("Appointments in a date range", "GET", "/appointments/range", query=[("start", "{{today}}"), ("end", "{{inAWeek}}")]),
    req("Appointments by status", "GET", "/appointments/status", query=[("status", "scheduled")]),
    req("Update appointment", "PUT", "/appointments/{{appointmentId}}", {"pet_id": "{{petId}}", "client_id": "{{clientId}}",
        "veterinarian_id": "{{vetId}}", "appointment_date": "{{inThreeDays}}", "reason": "Annual checkup and vaccines", "duration": 45}),
    req("Pet's appointments", "GET", "/pets/{{petId}}/appointments"),
    req("Client's appointments", "GET", "/clients/{{clientId}}/appointments"),
    req("Veterinarian's appointments", "GET", "/veterinarians/{{vetId}}/appointments"),
    req("Complete appointment", "PATCH", "/appointments/{{appointmentId}}/status", {"status": "completed"}),
])

medical = folder("Medical history (medical-service)", "", [
    req("Create medical record", "POST", "/medical-records", {"pet_id": "{{petId}}", "appointment_id": "{{appointmentId}}",
        "date": "{{today}}", "chief_complaint": "Limping on left leg", "diagnosis": "Sprain", "weight": 12.5},
        tests=capture("recordId", "id")),
    req("List medical records", "GET", "/medical-records"),
    req("Update medical record", "PUT", "/medical-records/{{recordId}}", {"pet_id": "{{petId}}", "appointment_id": "{{appointmentId}}",
        "date": "{{today}}", "chief_complaint": "Limping on left leg", "diagnosis": "Grade 1 sprain", "weight": 12.5}),
    req("Pet's medical records", "GET", "/pets/{{petId}}/medical-records"),
    req("Create treatment", "POST", "/treatments", {"medical_record_id": "{{recordId}}", "name": "Cold compress", "date": "{{today}}",
        "cost": 25}, tests=capture("treatmentId", "id")),
    req("List treatments", "GET", "/treatments"),
    req("Get treatment", "GET", "/treatments/{{treatmentId}}"),
    req("Update treatment", "PUT", "/treatments/{{treatmentId}}", {"medical_record_id": "{{recordId}}", "name": "Cold compress, twice daily",
        "date": "{{today}}", "cost": 30}),
    req("Create medication", "POST", "/medications", {"medical_record_id": "{{recordId}}", "name": "Carprofen", "dosage": "25mg",
        "frequency": "twice daily", "route": "oral", "start_date": "{{today}}", "end_date": "{{inAWeek}}"},
        tests=capture("medicationId", "id")),
    req("List medications", "GET", "/medications"),
    req("Get medication", "GET", "/medications/{{medicationId}}"),
    req("Update medication", "PUT", "/medications/{{medicationId}}", {"medical_record_id": "{{recordId}}", "name": "Carprofen",
        "dosage": "25mg", "frequency": "once daily", "route": "oral", "start_date": "{{today}}", "end_date": "{{inAWeek}}"}),
    req("Schedule vaccination", "POST", "/vaccinations", {"pet_id": "{{petId}}", "vaccine_name": "Rabies", "manufacturer": "VetPharma",
        "next_due_date": "{{inFiveDays}}"}, tests=capture("vaccinationId", "id")),
    req("List vaccinations", "GET", "/vaccinations"),
    req("Due vaccinations", "GET", "/vaccinations/due", query=[("days", "30")]),
    req("Overdue vaccinations", "GET", "/vaccinations/overdue"),
    req("Get vaccination", "GET", "/vaccinations/{{vaccinationId}}"),
    req("Update vaccination", "PUT", "/vaccinations/{{vaccinationId}}", {"pet_id": "{{petId}}", "vaccine_name": "Rabies",
        "manufacturer": "VetPharma", "lot_number": "LOT-42", "next_due_date": "{{inFiveDays}}"}),
    req("Complete vaccination", "PATCH", "/vaccinations/{{vaccinationId}}/complete", {"veterinarian_id": "{{vetId}}", "side_effects": "none"}),
    req("Pet's vaccinations", "GET", "/pets/{{petId}}/vaccinations"),
    req("Schedule booster", "POST", "/vaccinations", {"pet_id": "{{petId}}", "vaccine_name": "Rabies booster",
        "next_due_date": "{{inAMonth}}"}, tests=capture("boosterId", "id")),
    req("Cancel booster", "PATCH", "/vaccinations/{{boosterId}}/cancel"),
    req("Schedule surgery", "POST", "/surgeries", {"pet_id": "{{petId}}", "veterinarian_id": "{{vetId}}", "medical_record_id": "{{recordId}}",
        "name": "Ligament repair", "type": "orthopedic", "surgery_date": "{{tomorrow}}"}, tests=capture("surgeryId", "id")),
    req("List surgeries", "GET", "/surgeries"),
    req("Get surgery", "GET", "/surgeries/{{surgeryId}}"),
    req("Surgeries scheduled in a range", "GET", "/surgeries/scheduled", query=[("start_date", "{{todayDate}}"), ("end_date", "{{inAWeekDate}}")]),
    req("Update surgery", "PUT", "/surgeries/{{surgeryId}}", {"pet_id": "{{petId}}", "veterinarian_id": "{{vetId}}",
        "medical_record_id": "{{recordId}}", "name": "Ligament repair", "type": "orthopedic", "surgery_date": "{{tomorrow}}",
        "anesthesia": "Isoflurane"}),
    req("Start surgery", "PATCH", "/surgeries/{{surgeryId}}/start"),
    req("Surgeries by status", "GET", "/surgeries/status", query=[("status", "in_progress")]),
    req("Complete surgery", "PATCH", "/surgeries/{{surgeryId}}/complete", {"post_op_care": "Crate rest for two weeks"}),
    req("Pet's surgeries", "GET", "/pets/{{petId}}/surgeries"),
    req("Schedule dental cleaning", "POST", "/surgeries", {"pet_id": "{{petId}}", "veterinarian_id": "{{vetId}}",
        "name": "Dental cleaning", "type": "dental", "surgery_date": "{{inAWeek}}"}, tests=capture("dentalId", "id")),
    req("Cancel dental cleaning", "PATCH", "/surgeries/{{dentalId}}/cancel"),
    req("Get medical record (with treatments, medications, vaccinations, surgeries)", "GET", "/medical-records/{{recordId}}"),
])

billing = folder("Invoices and payments (billing-service)", "", [
    req("Create invoice", "POST", "/invoices", {"client_id": "{{clientId}}", "pet_id": "{{petId}}", "issue_date": "{{today}}",
        "due_date": "{{inAMonth}}", "items": [
            {"description": "Ligament repair", "item_type": "surgery", "quantity": 1, "unit_price": 450},
            {"description": "Carprofen", "item_type": "medication", "quantity": 2, "unit_price": 12.5}]},
        tests=capture("invoiceId", "id")),
    req("List invoices", "GET", "/invoices"),
    req("Get invoice", "GET", "/invoices/{{invoiceId}}"),
    req("Update invoice", "PUT", "/invoices/{{invoiceId}}", {"due_date": "{{inAMonth}}", "notes": "Pay at reception"}),
    req("Invoices by status", "GET", "/invoices/status/pending"),
    req("Overdue invoices", "GET", "/invoices/overdue"),
    req("Client's invoices", "GET", "/clients/{{clientId}}/invoices"),
    req("Pet's invoices", "GET", "/pets/{{petId}}/invoices"),
    req("Record payment", "POST", "/payments", {"invoice_id": "{{invoiceId}}", "payment_date": "{{today}}", "amount": 475,
        "payment_method": "credit_card", "transaction_id": "TXN-{{runId}}"}, tests=capture("paymentId", "id")),
    req("List payments", "GET", "/payments"),
    req("Get payment", "GET", "/payments/{{paymentId}}"),
    req("Update payment", "PUT", "/payments/{{paymentId}}", {"invoice_id": "{{invoiceId}}", "payment_date": "{{today}}", "amount": 475,
        "payment_method": "credit_card", "transaction_id": "TXN-{{runId}}", "notes": "Paid in full at reception"}),
    req("Invoice's payments", "GET", "/invoices/{{invoiceId}}/payments"),
    req("Create consultation invoice", "POST", "/invoices", {"client_id": "{{clientId}}", "pet_id": "{{petId}}", "issue_date": "{{today}}",
        "due_date": "{{inAMonth}}", "items": [{"description": "Consultation", "item_type": "consultation", "quantity": 1, "unit_price": 60}]},
        tests=capture("consultationInvoiceId", "id")),
    req("Cancel consultation invoice", "PATCH", "/invoices/{{consultationInvoiceId}}/cancel"),
])

cleanup = folder("Clean up (deletes what the run created)", "Run last. Deletion rules apply: a client with pets, a veterinarian with appointments and an invoice with payments can't be deleted (409).", [
    req("Delete invoice with payments is refused", "DELETE", "/invoices/{{invoiceId}}", tests=expect(409)),
    req("Delete pet with paid invoices is refused", "DELETE", "/pets/{{petId}}", tests=expect(409)),
    req("Delete payment", "DELETE", "/payments/{{paymentId}}"),
    req("Delete invoice", "DELETE", "/invoices/{{invoiceId}}"),
    req("Delete cancelled invoice", "DELETE", "/invoices/{{consultationInvoiceId}}"),
    req("Delete treatment", "DELETE", "/treatments/{{treatmentId}}"),
    req("Delete medication", "DELETE", "/medications/{{medicationId}}"),
    req("Delete medical record", "DELETE", "/medical-records/{{recordId}}"),
    req("Delete surgery", "DELETE", "/surgeries/{{surgeryId}}"),
    req("Delete cancelled surgery", "DELETE", "/surgeries/{{dentalId}}"),
    req("Delete vaccination", "DELETE", "/vaccinations/{{vaccinationId}}"),
    req("Delete cancelled booster", "DELETE", "/vaccinations/{{boosterId}}"),
    req("Delete client with pets is refused", "DELETE", "/clients/{{clientId}}", tests=expect(409)),
    req("Delete veterinarian with appointments is refused", "DELETE", "/veterinarians/{{vetId}}", tests=expect(409)),
    req("Delete appointment", "DELETE", "/appointments/{{appointmentId}}"),
    req("Delete veterinarian", "DELETE", "/veterinarians/{{vetId}}"),
    req("Delete allergy", "DELETE", "/allergies/{{allergyId}}"),
    req("Delete pet (other services delete its data after it)", "DELETE", "/pets/{{petId}}"),
    req("Delete client", "DELETE", "/clients/{{clientId}}"),
])

collection = {
    "info": {
        "name": "vet-go microservices API",
        "description": "Every route of the API gateway, ordered as one clinic workflow. Run the folders top to bottom "
                       "(or the whole collection): the admin login stores the token, and each create stores the new record's ID for "
                       "later requests. Set baseUrl to your gateway (default http://localhost:8080/api/v1) and adminEmail "
                       "and adminPassword to the ADMIN_EMAIL and ADMIN_PASSWORD auth-service was started with.",
        "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
    },
    "auth": {"type": "bearer", "bearer": [{"key": "token", "value": "{{token}}", "type": "string"}]},
    "event": [{"listen": "prerequest", "script": {"type": "text/javascript", "exec": prerequest}}],
    "variable": [{"key": "baseUrl", "value": "http://localhost:8080/api/v1"},
                 {"key": "adminEmail", "value": "admin@example.com"},
                 {"key": "adminPassword", "value": "change-this-admin-password"}] + [
        {"key": k, "value": ""} for k in ["runId", "token", "staffToken", "staffId", "clientId", "petId", "allergyId", "vetId", "appointmentId", "recordId",
                                          "treatmentId", "medicationId", "vaccinationId", "boosterId", "surgeryId", "dentalId",
                                          "invoiceId", "paymentId", "consultationInvoiceId"]],
    "item": [auth, users, clients, appointments, medical, billing, cleanup],
}

with open(sys.argv[1], "w") as f:
    json.dump(collection, f, indent=2)
    f.write("\n")

count = sum(len(fld["item"]) for fld in collection["item"])
print(f"{count} requests")
