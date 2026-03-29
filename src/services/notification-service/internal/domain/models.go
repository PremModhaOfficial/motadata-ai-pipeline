// Package domain provides domain entity types for the notification service.
// [traces-to: ALL]
package domain

import "time"

// SMTPConfiguration holds SMTP server settings for a tenant.
type SMTPConfiguration struct {
	ID         string    `msgpack:"id"`
	TenantID   string    `msgpack:"tenant_id"`
	Host       string    `msgpack:"host"`
	Port       int       `msgpack:"port"`
	Username   string    `msgpack:"username"`
	Password   string    `msgpack:"password"`
	FromEmail  string    `msgpack:"from_email"`
	FromName   string    `msgpack:"from_name"`
	UseTLS     bool      `msgpack:"use_tls"`
	IsActive   bool      `msgpack:"is_active"`
	Version    int       `msgpack:"version"`
	CreatedAt  time.Time `msgpack:"created_at"`
	UpdatedAt  time.Time `msgpack:"updated_at"`
}

// EmailTemplate defines a reusable email template.
type EmailTemplate struct {
	ID        string    `msgpack:"id"`
	TenantID  string    `msgpack:"tenant_id"`
	EventType string    `msgpack:"event_type"`
	Name      string    `msgpack:"name"`
	Subject   string    `msgpack:"subject"`
	BodyHTML  string    `msgpack:"body_html"`
	BodyText  string    `msgpack:"body_text"`
	IsActive  bool      `msgpack:"is_active"`
	Version   int       `msgpack:"version"`
	CreatedAt time.Time `msgpack:"created_at"`
	UpdatedAt time.Time `msgpack:"updated_at"`
}

// EmailDelivery records an email send attempt.
type EmailDelivery struct {
	ID         string    `msgpack:"id"`
	TenantID   string    `msgpack:"tenant_id"`
	TemplateID string    `msgpack:"template_id"`
	Recipient  string    `msgpack:"recipient"`
	Subject    string    `msgpack:"subject"`
	Status     string    `msgpack:"status"`
	ErrorMsg   string    `msgpack:"error_msg"`
	SentAt     time.Time `msgpack:"sent_at"`
	CreatedAt  time.Time `msgpack:"created_at"`
}
