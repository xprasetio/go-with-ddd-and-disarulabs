package email

import (
	"context"
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"go-boilerplate/config"
)

type SMTPMailer struct {
	host     string
	port     string
	username string
	password string
	from     string
}

func NewSMTPMailer(cfg *config.Config) *SMTPMailer {
	return &SMTPMailer{
		host:     cfg.SMTPHost,
		port:     cfg.SMTPPort,
		username: cfg.SMTPUsername,
		password: cfg.SMTPPassword,
		from:     cfg.SMTPFrom,
	}
}

func (m *SMTPMailer) SendVerificationCode(ctx context.Context, toEmail, toName, code string) error {
	if m.host == "" || m.port == "" || m.from == "" {
		log.Printf("verification code for %s: %s", toEmail, code)
		return nil
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	name := strings.TrimSpace(toName)
	if name == "" {
		name = toEmail
	}

	subject := "Kode Verifikasi Email"
	body := fmt.Sprintf("Halo %s,\n\nKode verifikasi email kamu adalah: %s\nKode ini berlaku selama 10 menit.\n\nAbaikan email ini jika kamu tidak merasa melakukan registrasi.", name, code)
	message := strings.Join([]string{
		"From: " + m.from,
		"To: " + toEmail,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	addr := m.host + ":" + m.port
	var auth smtp.Auth
	if m.username != "" || m.password != "" {
		auth = smtp.PlainAuth("", m.username, m.password, m.host)
	}

	return smtp.SendMail(addr, auth, m.from, []string{toEmail}, []byte(message))
}
