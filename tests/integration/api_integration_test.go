package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"

	"go-vet/infrastructure/database"
	"go-vet/routes"
)

type IntegrationTestSuite struct {
	suite.Suite
	router *gin.Engine
	db     *database.DB
}

func (suite *IntegrationTestSuite) SetupSuite() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Set up test database environment variables
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "postgres")
	os.Setenv("DB_NAME", "vet_go_test")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_SSLMODE", "disable")
	os.Setenv("DB_TIMEZONE", "UTC")
	os.Setenv("JWT_SECRET_KEY", "test_secret_key_for_integration_testing")
	os.Setenv("JWT_ISSUER", "vet-go-integration-test")
	os.Setenv("JWT_TIMEOUT_HOURS", "24")

	// Try to initialize database connection
	db, err := database.ConnectDatabase()
	if err != nil {
		suite.T().Logf("Database connection error: %v", err)
		suite.T().Skip("Skipping integration tests: database not available")
		return
	}
	suite.db = db

	// Setup router
	suite.router = routes.SetupRouter(db)

	// Clean database tables
	suite.cleanDatabase()
}

func (suite *IntegrationTestSuite) SetupTest() {
	// Clean database before each test
	suite.cleanDatabase()
}

func (suite *IntegrationTestSuite) TearDownSuite() {
	// Clean up database connection
	if suite.db != nil {
		suite.cleanDatabase()
	}
}

func (suite *IntegrationTestSuite) cleanDatabase() {
	if suite.db == nil {
		return
	}

	// Delete in order to respect foreign key constraints
	tables := []string{
		"invoices", "appointments", "surgeries", "vaccinations", "allergies",
		"medical_records", "treatments", "medications",
		"pets", "clients", "veterinarians", "users", "audit_logs",
	}

	for _, table := range tables {
		suite.db.Exec(fmt.Sprintf("DELETE FROM %s", table))
	}
}

func TestIntegrationTestSuite(t *testing.T) {
	// Skip integration tests if not running in integration mode
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	// Integration tests require a running PostgreSQL database (see
	// `make docker-up`); the suite skips itself if it can't connect.
	suite.Run(t, new(IntegrationTestSuite))
}

// Test 1: User Registration and Authentication Flow
func (suite *IntegrationTestSuite) TestUserRegistrationAndAuthenticationFlow() {
	// Register a new user. The requested role must be ignored:
	// self-registration always creates a least-privileged "user".
	w := suite.request("POST", "/auth/register", "", map[string]string{
		"email":    "testuser@example.com",
		"password": "securepassword123",
		"name":     "Test User",
		"role":     "veterinarian",
	})
	suite.Require().Equal(http.StatusCreated, w.Code, "User registration should succeed: %s", w.Body)
	suite.data(w)

	// Registering the same email again is a conflict
	w = suite.request("POST", "/auth/register", "", map[string]string{
		"email":    "testuser@example.com",
		"password": "securepassword123",
		"name":     "Test User",
	})
	suite.Equal(http.StatusConflict, w.Code, "Duplicate registration should be rejected")

	// Wrong password is rejected
	w = suite.request("POST", "/auth/login", "", map[string]string{
		"email":    "testuser@example.com",
		"password": "wrong-password",
	})
	suite.Equal(http.StatusUnauthorized, w.Code, "Login with wrong password should fail")

	// Login with the registered user
	w = suite.request("POST", "/auth/login", "", map[string]string{
		"email":    "testuser@example.com",
		"password": "securepassword123",
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Login should succeed: %s", w.Body)

	login := suite.data(w)
	token, _ := login["token"].(string)
	suite.Require().NotEmpty(token, "Login should return a token")
	suite.Equal("user", login["role"], "Self-registration must not grant the requested role")

	// The token grants access to protected routes
	w = suite.request("GET", "/api/v1/clients", token, nil)
	suite.Equal(http.StatusOK, w.Code, "Token should authorize protected routes")
}

// Test 2: Complete Client and Pet Management Flow
func (suite *IntegrationTestSuite) TestClientAndPetManagementFlow() {
	token := suite.setupAuth()

	// Step 1: Create a client
	w := suite.request("POST", "/api/v1/clients", token, map[string]string{
		"first_name": "John",
		"last_name":  "Doe",
		"email":      "john.doe@example.com",
		"phone":      "+1234567890",
		"address":    "123 Main Street, City",
	})
	suite.Require().Equal(http.StatusCreated, w.Code, "Client creation should succeed: %s", w.Body)
	clientID := suite.id(suite.data(w), "client_id")

	// Step 2: Get all clients
	w = suite.request("GET", "/api/v1/clients", token, nil)
	suite.Equal(http.StatusOK, w.Code, "Get clients should succeed")
	suite.Len(suite.dataList(w), 1, "Exactly one client should exist")

	// Step 3: Create a pet for the client
	dateOfBirth := time.Now().AddDate(-2, 0, 0).Format(time.RFC3339)
	w = suite.request("POST", "/api/v1/pets", token, map[string]interface{}{
		"name":          "Buddy",
		"species":       "Dog",
		"breed":         "Golden Retriever",
		"date_of_birth": dateOfBirth,
		"client_id":     clientID,
	})
	suite.Require().Equal(http.StatusCreated, w.Code, "Pet creation should succeed: %s", w.Body)
	petID := suite.id(suite.data(w), "pet_id")

	// Step 4: Get pet by ID
	w = suite.request("GET", fmt.Sprintf("/api/v1/pets/%d", petID), token, nil)
	suite.Require().Equal(http.StatusOK, w.Code, "Get pet should succeed")
	suite.Equal("Buddy", suite.data(w)["name"])

	// Step 5: Update pet information
	w = suite.request("PUT", fmt.Sprintf("/api/v1/pets/%d", petID), token, map[string]interface{}{
		"name":          "Buddy Updated",
		"species":       "Dog",
		"breed":         "Golden Retriever",
		"date_of_birth": dateOfBirth,
		"client_id":     clientID,
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Pet update should succeed: %s", w.Body)

	w = suite.request("GET", fmt.Sprintf("/api/v1/pets/%d", petID), token, nil)
	suite.Equal("Buddy Updated", suite.data(w)["name"], "Pet update should be persisted")

	// Step 6: Update client information
	w = suite.request("PUT", fmt.Sprintf("/api/v1/clients/%d", clientID), token, map[string]string{
		"first_name": "John Updated",
		"last_name":  "Doe",
		"email":      "john.doe@example.com",
		"phone":      "+1234567890",
		"address":    "456 New Street, City",
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Client update should succeed: %s", w.Body)

	w = suite.request("GET", fmt.Sprintf("/api/v1/clients/%d", clientID), token, nil)
	client := suite.data(w)
	suite.Equal("John Updated", client["first_name"], "Client update should be persisted")
	suite.Equal("456 New Street, City", client["address"])
}

// Test 3: Veterinarian and Appointment Booking Flow
func (suite *IntegrationTestSuite) TestVeterinarianAndAppointmentFlow() {
	token := suite.setupAuth()

	// Step 1: Create a veterinarian (this endpoint answers 200, not 201)
	vetID := suite.createVeterinarian(token, "dr.smith@example.com")

	// Step 2: Create client and pet for appointment
	_, petID := suite.createClientAndPet(token)

	// Step 3: Book an appointment
	appointmentDate := time.Now().AddDate(0, 0, 7).UTC().Truncate(time.Second).Format(time.RFC3339)
	w := suite.request("POST", "/api/v1/appointments", token, map[string]interface{}{
		"pet_id":                 petID,
		"veterinarian_id":        vetID,
		"date":                   appointmentDate,
		"reason_for_appointment": "Annual checkup",
	})
	suite.Require().Equal(http.StatusCreated, w.Code, "Appointment creation should succeed: %s", w.Body)
	appointmentID := suite.id(suite.data(w), "appointment_id")

	// Step 4: Get appointment by ID
	w = suite.request("GET", fmt.Sprintf("/api/v1/appointments/%d", appointmentID), token, nil)
	suite.Require().Equal(http.StatusOK, w.Code, "Get appointment should succeed")
	appointment := suite.data(w)
	suite.Equal("Annual checkup", appointment["reason_for_appointment"])
	suite.Equal(float64(petID), appointment["pet_id"])

	// Step 5: Update the appointment
	w = suite.request("PUT", fmt.Sprintf("/api/v1/appointments/%d", appointmentID), token, map[string]interface{}{
		"pet_id":                 petID,
		"veterinarian_id":        vetID,
		"date":                   appointmentDate,
		"reason_for_appointment": "Annual checkup - Updated",
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Appointment update should succeed: %s", w.Body)

	w = suite.request("GET", fmt.Sprintf("/api/v1/appointments/%d", appointmentID), token, nil)
	suite.Equal("Annual checkup - Updated", suite.data(w)["reason_for_appointment"],
		"Appointment update should be persisted")

	// Step 6: An appointment without a reason is rejected
	w = suite.request("POST", "/api/v1/appointments", token, map[string]interface{}{
		"pet_id":          petID,
		"veterinarian_id": vetID,
		"date":            appointmentDate,
	})
	suite.Equal(http.StatusBadRequest, w.Code, "Appointment without a reason should be rejected")
}

// Test 4: Medication and Treatment Management Flow
func (suite *IntegrationTestSuite) TestMedicationAndTreatmentFlow() {
	token := suite.setupAuth()

	// Step 1: Create a medication (this endpoint answers 200, not 201)
	w := suite.request("POST", "/api/v1/medications", token, map[string]interface{}{
		"name":        "Antibiotics",
		"description": "General purpose antibiotics",
		"price":       25.50,
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Medication creation should succeed: %s", w.Body)
	medicationID := suite.id(suite.data(w), "id")

	// Step 2: Get all medications
	w = suite.request("GET", "/api/v1/medications", token, nil)
	suite.Equal(http.StatusOK, w.Code, "Get medications should succeed")
	suite.Len(suite.dataList(w), 1)

	// Step 3: Create treatment (this endpoint answers 200, not 201)
	w = suite.request("POST", "/api/v1/treatments", token, map[string]interface{}{
		"name":        "Infection Treatment",
		"description": "Treatment for bacterial infection",
		"cost":        100.00,
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Treatment creation should succeed: %s", w.Body)
	treatmentID := suite.id(suite.data(w), "treatment_id")

	// Step 4: Update treatment
	w = suite.request("PUT", fmt.Sprintf("/api/v1/treatments/%d", treatmentID), token, map[string]interface{}{
		"name":        "Infection Treatment - Updated",
		"description": "Treatment for bacterial infection - completed",
		"cost":        120.00,
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Treatment update should succeed: %s", w.Body)

	w = suite.request("GET", fmt.Sprintf("/api/v1/treatments/%d", treatmentID), token, nil)
	treatment := suite.data(w)
	suite.Equal("Infection Treatment - Updated", treatment["name"], "Treatment update should be persisted")
	suite.Equal(120.0, treatment["cost"])

	// Step 5: Update medication
	w = suite.request("PUT", fmt.Sprintf("/api/v1/medications/%d", medicationID), token, map[string]interface{}{
		"name":        "Antibiotics Updated",
		"description": "General purpose antibiotics - prescription required",
		"price":       30.00,
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Medication update should succeed: %s", w.Body)

	w = suite.request("GET", fmt.Sprintf("/api/v1/medications/%d", medicationID), token, nil)
	medication := suite.data(w)
	suite.Equal("Antibiotics Updated", medication["name"], "Medication update should be persisted")
	suite.Equal(30.0, medication["price"])
}

// Test 5: Invoice Management Flow
func (suite *IntegrationTestSuite) TestInvoiceManagementFlow() {
	token := suite.setupAuth()
	clientID, petID := suite.createClientAndPet(token)

	// Step 0: Create a veterinarian and appointment (required for invoice)
	vetID := suite.createVeterinarian(token, "dr.invoice@example.com")

	w := suite.request("POST", "/api/v1/appointments", token, map[string]interface{}{
		"pet_id":                 petID,
		"veterinarian_id":        vetID,
		"date":                   time.Now().AddDate(0, 0, 1).Format(time.RFC3339),
		"reason_for_appointment": "Checkup for invoice",
	})
	suite.Require().Equal(http.StatusCreated, w.Code, "Appointment creation should succeed: %s", w.Body)
	appointmentID := suite.id(suite.data(w), "appointment_id")

	// Step 1: Create an invoice (this endpoint answers 200, not 201)
	invoiceDate := time.Now().Format(time.RFC3339)
	w = suite.request("POST", "/api/v1/invoices", token, map[string]interface{}{
		"client_id":      clientID,
		"appointment_id": appointmentID,
		"total":          150.00,
		"date":           invoiceDate,
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Invoice creation should succeed: %s", w.Body)
	invoiceID := suite.id(suite.data(w), "invoice_id")

	// Step 2: Get invoice by ID
	w = suite.request("GET", fmt.Sprintf("/api/v1/invoices/%d", invoiceID), token, nil)
	suite.Require().Equal(http.StatusOK, w.Code, "Get invoice should succeed")
	suite.Equal(150.0, suite.data(w)["total"])

	// Step 3: Update invoice (update total)
	w = suite.request("PUT", fmt.Sprintf("/api/v1/invoices/%d", invoiceID), token, map[string]interface{}{
		"client_id":      clientID,
		"appointment_id": appointmentID,
		"total":          175.00,
		"date":           invoiceDate,
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Invoice update should succeed: %s", w.Body)

	w = suite.request("GET", fmt.Sprintf("/api/v1/invoices/%d", invoiceID), token, nil)
	suite.Equal(175.0, suite.data(w)["total"], "Invoice update should be persisted")

	// Step 4: Get all invoices
	w = suite.request("GET", "/api/v1/invoices", token, nil)
	suite.Equal(http.StatusOK, w.Code, "Get all invoices should succeed")
	suite.Len(suite.dataList(w), 1)
}

// Test 6: Error Handling and Edge Cases
func (suite *IntegrationTestSuite) TestErrorHandlingAndEdgeCases() {
	token := suite.setupAuth()

	// Test 1: Get non-existent client
	w := suite.request("GET", "/api/v1/clients/99999", token, nil)
	suite.Equal(http.StatusNotFound, w.Code, "Should return 404 for non-existent client")

	// Test 2: Phone and address are required for a client
	w = suite.request("POST", "/api/v1/clients", token, map[string]string{
		"first_name": "Test",
		"last_name":  "Client",
		"email":      "minimal@test.com",
	})
	suite.Equal(http.StatusBadRequest, w.Code, "Client without phone and address should be rejected")

	// Test 3: Invalid ID format
	w = suite.request("GET", "/api/v1/clients/not-a-number", token, nil)
	suite.Equal(http.StatusBadRequest, w.Code, "Should return 400 for a non-numeric ID")

	// Test 4: Access without authentication
	w = suite.request("GET", "/api/v1/clients", "", nil)
	suite.Equal(http.StatusUnauthorized, w.Code, "Should return 401 without authentication")

	// Test 5: Access with an invalid token
	w = suite.request("GET", "/api/v1/clients", "not.a.valid.token", nil)
	suite.Equal(http.StatusUnauthorized, w.Code, "Should return 401 with an invalid token")

	// Test 6: Create pet with non-existent client
	w = suite.request("POST", "/api/v1/pets", token, map[string]interface{}{
		"name":          "Orphan Pet",
		"species":       "Cat",
		"breed":         "Siamese",
		"date_of_birth": time.Now().AddDate(-1, 0, 0).Format(time.RFC3339),
		"client_id":     99999, // Non-existent client
	})
	// The request must be rejected. (Today the foreign-key violation
	// surfaces as a 500; a 400/404 would be more accurate.)
	suite.GreaterOrEqual(w.Code, http.StatusBadRequest,
		"Should fail when creating pet with non-existent client, got %d", w.Code)

	w = suite.request("GET", "/api/v1/pets", token, nil)
	suite.Require().Equal(http.StatusOK, w.Code)
	suite.Empty(suite.dataList(w), "No pet should have been created")
}

// Helper Functions

// request sends a JSON request through the router. An empty token sends no
// Authorization header; a nil body sends no body.
func (suite *IntegrationTestSuite) request(method, path, token string, body interface{}) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		suite.Require().NoError(err)
		reader = bytes.NewReader(jsonData)
	} else {
		reader = bytes.NewReader(nil)
	}

	req, err := http.NewRequest(method, path, reader)
	suite.Require().NoError(err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	return w
}

// envelope decodes the standard {"status": ..., "data": ...} response and
// checks that it reports success.
func (suite *IntegrationTestSuite) envelope(w *httptest.ResponseRecorder) interface{} {
	var response map[string]interface{}
	suite.Require().NoError(json.Unmarshal(w.Body.Bytes(), &response), "response is not JSON: %s", w.Body)
	suite.Require().Equal("success", response["status"], "unexpected response: %s", w.Body)
	return response["data"]
}

// data returns the "data" object of a successful response.
func (suite *IntegrationTestSuite) data(w *httptest.ResponseRecorder) map[string]interface{} {
	data, ok := suite.envelope(w).(map[string]interface{})
	suite.Require().True(ok, "response data is not an object: %s", w.Body)
	return data
}

// dataList returns the "data" array of a successful response.
func (suite *IntegrationTestSuite) dataList(w *httptest.ResponseRecorder) []interface{} {
	data := suite.envelope(w)
	if data == nil {
		return nil // empty lists may be serialized as null or omitted
	}
	list, ok := data.([]interface{})
	suite.Require().True(ok, "response data is not an array: %s", w.Body)
	return list
}

// id extracts a positive numeric ID field from a response object.
func (suite *IntegrationTestSuite) id(data map[string]interface{}, key string) uint {
	value, ok := data[key].(float64)
	suite.Require().True(ok, "response has no numeric %q: %v", key, data)
	suite.Require().Positive(value, "%q should be positive", key)
	return uint(value)
}

// setupAuth registers and logs in a fresh user and returns its token.
func (suite *IntegrationTestSuite) setupAuth() string {
	email := fmt.Sprintf("testuser%d@example.com", time.Now().UnixNano())

	w := suite.request("POST", "/auth/register", "", map[string]string{
		"email":    email,
		"password": "securepassword123",
		"name":     "Test User",
	})
	suite.Require().Equal(http.StatusCreated, w.Code, "Registration should succeed: %s", w.Body)

	w = suite.request("POST", "/auth/login", "", map[string]string{
		"email":    email,
		"password": "securepassword123",
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Login should succeed: %s", w.Body)

	token, _ := suite.data(w)["token"].(string)
	suite.Require().NotEmpty(token, "Login should return a token")
	return token
}

// createVeterinarian creates a veterinarian and returns its ID.
func (suite *IntegrationTestSuite) createVeterinarian(token, email string) uint {
	w := suite.request("POST", "/api/v1/veterinarians", token, map[string]string{
		"first_name": "Sarah",
		"last_name":  "Smith",
		"email":      email,
		"phone":      "+9876543210",
		"specialty":  "Surgery",
	})
	suite.Require().Equal(http.StatusOK, w.Code, "Veterinarian creation should succeed: %s", w.Body)
	return suite.id(suite.data(w), "veterinarian_id")
}

// createClientAndPet creates a client with one pet and returns their IDs.
func (suite *IntegrationTestSuite) createClientAndPet(token string) (uint, uint) {
	suffix := time.Now().UnixNano()

	w := suite.request("POST", "/api/v1/clients", token, map[string]string{
		"first_name": "Client",
		"last_name":  "Test",
		"email":      fmt.Sprintf("client%d@example.com", suffix),
		"phone":      "+1234567890",
		"address":    "123 Test Street",
	})
	suite.Require().Equal(http.StatusCreated, w.Code, "Client creation should succeed: %s", w.Body)
	clientID := suite.id(suite.data(w), "client_id")

	w = suite.request("POST", "/api/v1/pets", token, map[string]interface{}{
		"name":          fmt.Sprintf("Pet%d", suffix),
		"species":       "Dog",
		"breed":         "Mixed",
		"date_of_birth": time.Now().AddDate(-1, 0, 0).Format(time.RFC3339),
		"client_id":     clientID,
	})
	suite.Require().Equal(http.StatusCreated, w.Code, "Pet creation should succeed: %s", w.Body)

	return clientID, suite.id(suite.data(w), "pet_id")
}
