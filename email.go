package main

import (
	"fmt"
	"net/smtp"
	"sort"
	"strings"
	"time"
)

// sendEmailNotification sends an email when appointments are found
func (ac *AppointmentChecker) sendEmailNotification(results []AppointmentResult) error {
	subject := "🎉 Appointments Available!"

	var bodyParts []string
	totalAppointments := 0

	for _, result := range results {
		if len(result.Appointments) == 0 {
			continue
		}

		totalAppointments += len(result.Appointments)
		bodyParts = append(bodyParts, fmt.Sprintf("📍 URL: %s", result.URL))
		bodyParts = append(bodyParts, fmt.Sprintf("📅 Available appointments (%d slots):", len(result.Appointments)))
		bodyParts = append(bodyParts, "")

		// Sort appointments by date and time
		var appointments []Appointment
		for _, apt := range result.Appointments {
			appointments = append(appointments, apt)
		}
		sort.Slice(appointments, func(i, j int) bool {
			return appointments[i].Date < appointments[j].Date ||
				(appointments[i].Date == appointments[j].Date && appointments[i].Time < appointments[j].Time)
		})

		// Group appointments by date
		dateGroups := make(map[string][]Appointment)
		for _, apt := range appointments {
			dateGroups[apt.Date] = append(dateGroups[apt.Date], apt)
		}

		// Sort dates
		var dates []string
		for date := range dateGroups {
			dates = append(dates, date)
		}
		sort.Strings(dates)

		// Format appointments by date with day of week
		for _, date := range dates {
			dayOfWeek := getDayOfWeek(date)
			bodyParts = append(bodyParts, fmt.Sprintf("  📆 %s (%s):", date, dayOfWeek))

			for _, apt := range dateGroups[date] {
				bodyParts = append(bodyParts, fmt.Sprintf("    ⏰ %s (%d min)", apt.Time, apt.Duration))
			}
			bodyParts = append(bodyParts, "")
		}
		bodyParts = append(bodyParts, strings.Repeat("-", 50))
		bodyParts = append(bodyParts, "")
	}

	body := fmt.Sprintf(`Hi there,

🎉 Great news! %d appointments are now available across %d URL(s):

%s

⚡ Please check the website immediately to book your appointment as slots may fill up quickly!

🕐 Time checked: %s

Best regards,
Your Appointment Checker Bot 🤖
`, totalAppointments, len(results), strings.Join(bodyParts, "\n"), time.Now().Format("2006-01-02 15:04:05"))

	return ac.sendEmail(subject, body)
}

// getDayOfWeek converts a date string (YYYY-MM-DD) to day of week
func getDayOfWeek(dateStr string) string {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return "Unknown"
	}
	return date.Weekday().String()
}

// sendEmail sends an email using SMTP
func (ac *AppointmentChecker) sendEmail(subject, body string) error {
	auth := smtp.PlainAuth("", ac.EmailConfig.FromEmail, ac.EmailConfig.FromPassword, ac.EmailConfig.SMTPHost)

	msg := fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s",
		ac.EmailConfig.ToEmail, subject, body)

	addr := ac.EmailConfig.SMTPHost + ":" + ac.EmailConfig.SMTPPort
	return smtp.SendMail(addr, auth, ac.EmailConfig.FromEmail, []string{ac.EmailConfig.ToEmail}, []byte(msg))
}
