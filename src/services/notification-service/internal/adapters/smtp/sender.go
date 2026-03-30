// Package smtp provides the SMTP sender adapter for the notification service.
// Uses net/smtp for email delivery. MailHog in dev mode (SMTP_HOST=mailhog, SMTP_PORT=1025).
// [traces-to: US-INC-05.4.05, US-INC-05.4.06]
package smtp

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"
)

// Sender implements ports.SMTPSender using net/smtp.
type Sender struct{}

// NewSender creates a new SMTP Sender.
func NewSender() *Sender {
	return &Sender{}
}

// Send sends an email via SMTP.
func (s *Sender) Send(_ context.Context, host string, port int, username, password, from, to, subject, body string, useTLS bool) error {
	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))

	headers := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n", from, to, subject)
	msg := []byte(headers + body)

	if useTLS {
		return s.sendTLS(addr, host, username, password, from, to, msg)
	}

	// Plain SMTP (suitable for MailHog in dev)
	var auth smtp.Auth
	if username != "" {
		auth = smtp.PlainAuth("", username, password, host)
	}

	return smtp.SendMail(addr, auth, from, strings.Split(to, ","), msg)
}

func (s *Sender) sendTLS(addr, host, username, password, from, to string, msg []byte) error {
	tlsConfig := &tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
	}

	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("smtp tls dial: %w", err)
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("smtp client: %w", err)
	}
	defer client.Close()

	if username != "" {
		auth := smtp.PlainAuth("", username, password, host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}

	recipients := strings.Split(to, ",")
	for _, rcpt := range recipients {
		if err := client.Rcpt(strings.TrimSpace(rcpt)); err != nil {
			return fmt.Errorf("smtp rcpt to %s: %w", rcpt, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}

	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp close data: %w", err)
	}

	return client.Quit()
}

// TestConnection tests SMTP connectivity.
func (s *Sender) TestConnection(_ context.Context, host string, port int, username, password string, useTLS bool) error {
	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))

	if useTLS {
		tlsConfig := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("smtp tls test: %w", err)
		}
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return fmt.Errorf("smtp client test: %w", err)
		}
		defer client.Close()
		if username != "" {
			auth := smtp.PlainAuth("", username, password, host)
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("smtp auth test: %w", err)
			}
		}
		return client.Quit()
	}

	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("smtp connect test: %w", err)
	}
	defer conn.Close()
	return nil
}
