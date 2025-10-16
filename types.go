package main

import (
	"encoding/json"
	"net/http"
)

// Appointment represents a single appointment slot
type Appointment struct {
	Timestamp int64  `json:"timestamp"`
	Date      string `json:"date"`
	Time      string `json:"time"`
	SlotID    int    `json:"slot_id"`
	Duration  int    `json:"duration"`
}

// FlexibleAppointments handles both array (when empty) and object (when populated) formats
type FlexibleAppointments map[string]Appointment

// UnmarshalJSON implements custom JSON unmarshaling for appointments field
func (fa *FlexibleAppointments) UnmarshalJSON(data []byte) error {
	// Try to unmarshal as array first (empty appointments case)
	var arr []interface{}
	if err := json.Unmarshal(data, &arr); err == nil {
		// If it's an array, initialize as empty map
		*fa = make(map[string]Appointment)
		return nil
	}

	// If array unmarshaling fails, try as object (populated appointments case)
	var obj map[string]Appointment
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}

	*fa = FlexibleAppointments(obj)
	return nil
}

// APIResponse represents the structure of the  API response
type APIResponse struct {
	Status int `json:"status"`
	Data   struct {
		Appointments FlexibleAppointments `json:"appointments"`
		ClosedDays   map[string]string    `json:"closed_days"`
	} `json:"data"`
}

// EmailConfig holds email configuration
type EmailConfig struct {
	SMTPHost     string
	SMTPPort     string
	FromEmail    string
	FromPassword string
	ToEmail      string
}

// AppointmentResult holds the result of checking a URL
type AppointmentResult struct {
	URL          string
	Appointments map[string]Appointment
	Error        error
}

// AppointmentChecker handles the monitoring logic
type AppointmentChecker struct {
	URLs        []string
	EmailConfig EmailConfig
	Client      *http.Client
}
