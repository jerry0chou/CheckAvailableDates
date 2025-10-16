package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

// NewAppointmentChecker creates a new appointment checker instance
func NewAppointmentChecker(urls []string, emailConfig EmailConfig) *AppointmentChecker {
	return &AppointmentChecker{
		URLs:        urls,
		EmailConfig: emailConfig,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// StartMonitoring begins the continuous monitoring process
func (ac *AppointmentChecker) StartMonitoring() {
	fmt.Printf("📅 Monitoring %d URLs for available appointments...\n", len(ac.URLs))
	fmt.Printf("📧 Will send notifications to: %s\n", ac.EmailConfig.ToEmail)
	fmt.Println("⏰ Checking every 30-60 minutes randomly")
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println(strings.Repeat("-", 50))

	for {
		ac.CheckAppointments()

		// Random interval between 30-60 minutes
		randomMinutes := rand.Intn(31) + 30 // 30-60 minutes
		nextCheck := time.Now().Add(time.Duration(randomMinutes) * time.Minute)

		fmt.Printf("⏳ Next check in %d minutes (at %s)\n", randomMinutes, nextCheck.Format("15:04:05"))
		time.Sleep(time.Duration(randomMinutes) * time.Minute)
	}
}

// CheckAppointments checks all URLs for available appointments
func (ac *AppointmentChecker) CheckAppointments() {
	fmt.Printf("\n🔄 Checking appointments at %s\n", time.Now().Format("2006-01-02 15:04:05"))

	var results []AppointmentResult

	for i, url := range ac.URLs {
		fmt.Printf("  [%d/%d] Checking: %s\n", i+1, len(ac.URLs), url)

		appointments, err := ac.checkSingleURLDetailed(url)
		if err != nil {
			fmt.Printf("    ❌ Error: %v\n", err)
			results = append(results, AppointmentResult{URL: url, Error: err})
			continue
		}

		if len(appointments) > 0 {
			fmt.Printf("    ✅ %d appointments found!\n", len(appointments))
			results = append(results, AppointmentResult{URL: url, Appointments: appointments})
		} else {
			fmt.Printf("    ⭕ No appointments available\n")
		}
	}

	// Filter results with appointments
	var availableResults []AppointmentResult
	for _, result := range results {
		if len(result.Appointments) > 0 {
			availableResults = append(availableResults, result)
		}
	}

	if len(availableResults) > 0 {
		fmt.Printf("\n🎉 Found appointments! Sending email notification...\n")
		err := ac.sendEmailNotification(availableResults)
		if err != nil {
			fmt.Printf("❌ Failed to send email: %v\n", err)
		} else {
			fmt.Printf("✅ Email notification sent successfully!\n")
		}
	} else {
		fmt.Printf("📭 No appointments found on any URL\n")
	}
}

// checkSingleURLDetailed checks a single URL for appointments and returns detailed appointment data
func (ac *AppointmentChecker) checkSingleURLDetailed(url string) (map[string]Appointment, error) {
	resp, err := ac.Client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var apiResponse APIResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return map[string]Appointment(apiResponse.Data.Appointments), nil
}
