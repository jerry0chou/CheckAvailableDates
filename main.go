package main

import (
	"fmt"
)

func main() {
	fmt.Println("🔍 Starting Appointment Checker...")

	// Load configuration
	emailConfig := NewEmailConfig()
	urls := GetMonitoringURLs()

	// Create appointment checker
	checker := NewAppointmentChecker(urls, emailConfig)

	// Start monitoring
	checker.StartMonitoring()
}
