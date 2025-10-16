package main

import (
	"fmt"
	"log"
	"os"
)

// NewEmailConfig creates and validates email configuration
func NewEmailConfig() EmailConfig {
	config := EmailConfig{
		SMTPHost:     getEnvOrDefault("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     getEnvOrDefault("SMTP_PORT", "587"),
		FromEmail:    getEnvOrDefault("FROM_EMAIL", ""),
		FromPassword: getEnvOrDefault("FROM_PASSWORD", ""),
		ToEmail:      getEnvOrDefault("TO_EMAIL", ""),
	}

	// Validate email configuration
	if config.FromEmail == "" || config.FromPassword == "" || config.ToEmail == "" {
		log.Fatal("❌ Please set FROM_EMAIL, FROM_PASSWORD, and TO_EMAIL environment variables")
	}

	return config
}

// getEnvOrDefault gets environment variable or returns default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetMonitoringURLs returns the URLs to monitor for appointments
func GetMonitoringURLs() []string {
	var urls []string

	// Check for configured URLs (up to 10 URLs supported)
	for i := 1; i <= 10; i++ {
		envKey := fmt.Sprintf("MONITOR_URL_%d", i)
		if url := os.Getenv(envKey); url != "" {
			urls = append(urls, url)
		}
	}

	return urls
}
