package notify

import (
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strings"
)

type EmailConfig struct {
	SMTPHost string
	SMTPPort string
	From     string
	Password string
	Enabled  bool
}

func LoadEmailConfig() *EmailConfig {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		return &EmailConfig{Enabled: false}
	}
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	return &EmailConfig{
		SMTPHost: host,
		SMTPPort: port,
		From:     os.Getenv("SMTP_FROM"),
		Password: os.Getenv("SMTP_PASSWORD"),
		Enabled:  true,
	}
}

type EmailSender struct {
	cfg *EmailConfig
}

func NewEmailSender(cfg *EmailConfig) *EmailSender {
	return &EmailSender{cfg: cfg}
}

func (s *EmailSender) IsEnabled() bool {
	return s.cfg.Enabled
}

// SendAssessmentComplete sends a notification when a candidate's assessment has been scored.
func (s *EmailSender) SendAssessmentComplete(toEmail, candidateName string, overallScore int) error {
	if !s.cfg.Enabled {
		log.Printf("email: skipping (not configured) → %s", toEmail)
		return nil
	}

	subject := "Your inVision U Assessment Results Are Ready"
	body := fmt.Sprintf(`Dear %s,

Your Situational Judgment Test and essay responses have been analyzed by our AI-powered scoring system.

Your assessment has been scored across 10 leadership dimensions. The admissions committee will review your complete profile, including Distance Traveled adjustments.

What happens next:
1. The committee reviews your full profile and adjusted scores
2. AI-generated interview questions are prepared based on your results
3. You will be contacted about the next steps in the selection process

Thank you for completing the inVision U candidate assessment.

Best regards,
inVision University Admissions Team

---
This is an automated message from inVision U Assessment Platform.
`, candidateName)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s",
		s.cfg.From, toEmail, subject, body)

	auth := smtp.PlainAuth("", s.cfg.From, s.cfg.Password, s.cfg.SMTPHost)
	addr := s.cfg.SMTPHost + ":" + s.cfg.SMTPPort

	if err := smtp.SendMail(addr, auth, s.cfg.From, []string{toEmail}, []byte(msg)); err != nil {
		return fmt.Errorf("notify.SendAssessmentComplete: %w", err)
	}

	log.Printf("email: sent assessment-complete to %s", toEmail)
	return nil
}

// SendStatusChange notifies a candidate about their shortlist status change.
func (s *EmailSender) SendStatusChange(toEmail, candidateName, status, note string) error {
	if !s.cfg.Enabled {
		log.Printf("email: skipping (not configured) → %s", toEmail)
		return nil
	}

	statusMessages := map[string]string{
		"shortlisted": "Congratulations! You have been shortlisted for the next stage of the admissions process.",
		"waitlisted":  "You have been placed on the waitlist. We will notify you if a spot becomes available.",
		"rejected":    "After careful review, we are unable to offer you a place at this time.",
		"pending":     "Your application status has been updated to pending review.",
	}

	statusMsg := statusMessages[status]
	if statusMsg == "" {
		statusMsg = "Your application status has been updated."
	}

	subject := fmt.Sprintf("inVision U — Application Status: %s", strings.Title(status))
	body := fmt.Sprintf(`Dear %s,

%s

%s

If you have any questions, please contact the admissions office.

Best regards,
inVision University Admissions Team
`, candidateName, statusMsg, noteSection(note))

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s",
		s.cfg.From, toEmail, subject, body)

	auth := smtp.PlainAuth("", s.cfg.From, s.cfg.Password, s.cfg.SMTPHost)
	addr := s.cfg.SMTPHost + ":" + s.cfg.SMTPPort

	if err := smtp.SendMail(addr, auth, s.cfg.From, []string{toEmail}, []byte(msg)); err != nil {
		return fmt.Errorf("notify.SendStatusChange: %w", err)
	}

	log.Printf("email: sent status-change (%s) to %s", status, toEmail)
	return nil
}

func noteSection(note string) string {
	if note == "" {
		return ""
	}
	return fmt.Sprintf("Committee note: %s", note)
}
