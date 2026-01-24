package config

import "os"

type Config struct {
	ServerPort            string
	ServerHost            string
	AuthServiceURL        string
	ClientServiceURL      string
	AppointmentServiceURL string
	MedicalServiceURL     string
	BillingServiceURL     string
	JWTSecretKey          string
	Environment           string
	LogLevel              string
	LogFormat             string
}

func LoadConfig() *Config {
	return &Config{
		ServerPort:            getEnv("SERVER_PORT", "8080"),
		ServerHost:            getEnv("SERVER_HOST", "0.0.0.0"),
		AuthServiceURL:        getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
		ClientServiceURL:      getEnv("CLIENT_SERVICE_URL", "http://localhost:8082"),
		AppointmentServiceURL: getEnv("APPOINTMENT_SERVICE_URL", "http://localhost:8083"),
		MedicalServiceURL:     getEnv("MEDICAL_SERVICE_URL", "http://localhost:8084"),
		BillingServiceURL:     getEnv("BILLING_SERVICE_URL", "http://localhost:8085"),
		JWTSecretKey:          getEnv("JWT_SECRET_KEY", "your-secret-key-change-this"),
		Environment:           getEnv("ENVIRONMENT", "development"),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		LogFormat:             getEnv("LOG_FORMAT", "json"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
