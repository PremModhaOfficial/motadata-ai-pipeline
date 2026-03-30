// Package application provides application services for the notification service.
// [traces-to: US-INC-05.4.05, US-INC-05.4.06]
package application

import (
	"bytes"
	"context"
	"fmt"
	"text/template"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"

	"github.com/motadata/platform/pkg/dal"
	"github.com/motadata/platform/pkg/errors"
	natspkg "github.com/motadata/platform/pkg/nats"
	"github.com/motadata/platform/services/notification-service/internal/domain"
	"github.com/motadata/platform/services/notification-service/internal/ports"
)

// SMTPService handles SMTP configuration operations.
type SMTPService struct {
	smtpRepo ports.SMTPConfigRepository
}

// NewSMTPService creates a new SMTPService.
func NewSMTPService(smtpRepo ports.SMTPConfigRepository) *SMTPService {
	return &SMTPService{smtpRepo: smtpRepo}
}

// Get retrieves SMTP configuration.
func (s *SMTPService) Get(ctx context.Context, tenantID string) ([]byte, error) {
	result, err := s.smtpRepo.Get(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("get smtp config: %w", err)
	}
	if result == nil || len(result) == 0 {
		return nil, domain.ErrSMTPNotConfigured
	}
	return result, nil
}

// Configure creates or updates SMTP configuration.
func (s *SMTPService) Configure(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	host, _ := data["host"].(string)
	if host == "" {
		return nil, errors.ErrValidation.WithMessage("host is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	data["tenant_id"] = tenantID
	data["is_active"] = true
	data["updated_at"] = now
	if _, ok := data["id"]; !ok {
		data["id"] = uuid.New().String()
		data["version"] = 1
		data["created_at"] = now
	}
	return s.smtpRepo.Upsert(ctx, tenantID, data)
}

// TestSMTP tests connectivity with given SMTP settings.
func (s *SMTPService) TestSMTP(ctx context.Context, sender ports.SMTPSender, data map[string]interface{}) error {
	host, _ := data["host"].(string)
	port := toInt(data["port"])
	username, _ := data["username"].(string)
	password, _ := data["password"].(string)
	useTLS, _ := data["use_tls"].(bool)
	return sender.TestConnection(ctx, host, port, username, password, useTLS)
}

// TemplateService handles email template operations.
type TemplateService struct {
	templateRepo ports.TemplateRepository
}

// NewTemplateService creates a new TemplateService.
func NewTemplateService(templateRepo ports.TemplateRepository) *TemplateService {
	return &TemplateService{templateRepo: templateRepo}
}

// Create creates an email template.
func (s *TemplateService) Create(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	name, _ := data["name"].(string)
	eventType, _ := data["event_type"].(string)
	if name == "" {
		return nil, errors.ErrValidation.WithMessage("name is required")
	}
	if eventType == "" {
		return nil, errors.ErrValidation.WithMessage("event_type is required")
	}
	// Check for duplicate event_type
	existing, _ := s.templateRepo.GetByEventType(ctx, tenantID, eventType)
	if existing != nil && len(existing) > 0 {
		var res dal.Result
		if err := msgpack.Unmarshal(existing, &res); err == nil && res.Total > 0 {
			return nil, domain.ErrTemplateExists
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	data["id"] = uuid.New().String()
	data["tenant_id"] = tenantID
	data["is_active"] = true
	data["version"] = 1
	data["is_deleted"] = false
	data["created_at"] = now
	data["updated_at"] = now

	return s.templateRepo.Create(ctx, tenantID, data)
}

// Get retrieves an email template.
func (s *TemplateService) Get(ctx context.Context, tenantID, templateID string) ([]byte, error) {
	result, err := s.templateRepo.GetByID(ctx, tenantID, templateID)
	if err != nil {
		return nil, fmt.Errorf("get template: %w", err)
	}
	if result == nil || len(result) == 0 {
		return nil, domain.ErrTemplateNotFound
	}
	return result, nil
}

// Update modifies an email template.
func (s *TemplateService) Update(ctx context.Context, tenantID, templateID string, data map[string]interface{}) ([]byte, error) {
	_, err := s.Get(ctx, tenantID, templateID)
	if err != nil {
		return nil, err
	}
	version := toInt(data["version"])
	delete(data, "version")
	data["updated_at"] = time.Now().UTC().Format(time.RFC3339)
	return s.templateRepo.Update(ctx, tenantID, templateID, data, version)
}

// Delete deletes an email template.
func (s *TemplateService) Delete(ctx context.Context, tenantID, templateID string) error {
	_, err := s.templateRepo.Delete(ctx, tenantID, templateID)
	return err
}

// List returns paginated email templates.
func (s *TemplateService) List(ctx context.Context, tenantID string, page, pageSize int) ([]byte, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return s.templateRepo.List(ctx, tenantID, page, pageSize)
}

// EmailDeliveryService handles email sending and delivery tracking.
type EmailDeliveryService struct {
	deliveryRepo ports.DeliveryRepository
	smtpRepo     ports.SMTPConfigRepository
	templateRepo ports.TemplateRepository
	sender       ports.SMTPSender
	pub          ports.EventPublisher
}

// NewEmailDeliveryService creates a new EmailDeliveryService.
func NewEmailDeliveryService(
	deliveryRepo ports.DeliveryRepository,
	smtpRepo ports.SMTPConfigRepository,
	templateRepo ports.TemplateRepository,
	sender ports.SMTPSender,
	pub ports.EventPublisher,
) *EmailDeliveryService {
	return &EmailDeliveryService{
		deliveryRepo: deliveryRepo,
		smtpRepo:     smtpRepo,
		templateRepo: templateRepo,
		sender:       sender,
		pub:          pub,
	}
}

// Sender returns the injected SMTPSender for use in SMTP test operations.
func (s *EmailDeliveryService) Sender() ports.SMTPSender {
	return s.sender
}

// Send sends an email using SMTP config and template rendering.
func (s *EmailDeliveryService) Send(ctx context.Context, tenantID string, data map[string]interface{}) ([]byte, error) {
	recipient, _ := data["recipient"].(string)
	eventType, _ := data["event_type"].(string)
	variables, _ := data["variables"].(map[string]interface{})

	if recipient == "" {
		return nil, errors.ErrValidation.WithMessage("recipient is required")
	}

	// Get SMTP config
	smtpBytes, err := s.smtpRepo.Get(ctx, tenantID)
	if err != nil || smtpBytes == nil || len(smtpBytes) == 0 {
		return nil, domain.ErrSMTPNotConfigured
	}
	smtpCfg := extractSMTPConfig(smtpBytes)
	if smtpCfg == nil {
		return nil, domain.ErrSMTPNotConfigured
	}

	// Get template if event_type is specified
	subject, _ := data["subject"].(string)
	body, _ := data["body"].(string)

	if eventType != "" {
		tmplBytes, _ := s.templateRepo.GetByEventType(ctx, tenantID, eventType)
		if tmplBytes != nil && len(tmplBytes) > 0 {
			tmpl := extractTemplate(tmplBytes)
			if tmpl != nil {
				subject = renderTemplate(tmpl.Subject, variables)
				body = renderTemplate(tmpl.BodyHTML, variables)
			}
		}
	}

	if subject == "" {
		subject = "Notification"
	}

	// Create delivery record
	deliveryID := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)
	deliveryData := map[string]interface{}{
		"id":         deliveryID,
		"tenant_id":  tenantID,
		"recipient":  recipient,
		"subject":    subject,
		"status":     "pending",
		"created_at": now,
	}
	s.deliveryRepo.Create(ctx, tenantID, deliveryData)

	// Send email
	err = s.sender.Send(ctx, smtpCfg.Host, smtpCfg.Port,
		smtpCfg.Username, smtpCfg.Password,
		smtpCfg.FromEmail, recipient, subject, body, smtpCfg.UseTLS)

	if err != nil {
		s.deliveryRepo.Update(ctx, tenantID, deliveryID, map[string]interface{}{
			"status":    "failed",
			"error_msg": err.Error(),
		})
		s.publishEvent(ctx, tenantID, "failed", domain.EmailFailedEvent{
			DeliveryID: deliveryID, TenantID: tenantID, Error: err.Error(),
		})
		return nil, fmt.Errorf("send email: %w", err)
	}

	s.deliveryRepo.Update(ctx, tenantID, deliveryID, map[string]interface{}{
		"status":  "sent",
		"sent_at": now,
	})
	s.publishEvent(ctx, tenantID, "sent", domain.EmailSentEvent{
		DeliveryID: deliveryID, TenantID: tenantID, Recipient: recipient,
	})

	return msgpack.Marshal(map[string]string{"delivery_id": deliveryID, "status": "sent"})
}

// HandlePasswordResetEvent processes password reset events (CSC-001).
func (s *EmailDeliveryService) HandlePasswordResetEvent(ctx context.Context, data []byte) error {
	var event struct {
		Email      string `msgpack:"email"`
		ResetToken string `msgpack:"reset_token"`
		TenantID   string `msgpack:"tenant_id"`
	}
	if err := msgpack.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("unmarshal password reset event: %w", err)
	}
	if event.Email == "" || event.TenantID == "" {
		return nil
	}
	_, err := s.Send(ctx, event.TenantID, map[string]interface{}{
		"recipient":  event.Email,
		"event_type": "password_reset",
		"variables": map[string]interface{}{
			"ResetToken": event.ResetToken,
			"Email":      event.Email,
		},
	})
	return err
}

// HandleWatcherNotification processes watcher notification events (CSC-005/006).
func (s *EmailDeliveryService) HandleWatcherNotification(ctx context.Context, data []byte) error {
	var event struct {
		IncidentID       string   `msgpack:"incident_id"`
		WatcherIDs       []string `msgpack:"watcher_ids"`
		NotificationType string   `msgpack:"notification_type"`
		EventSummary     string   `msgpack:"event_summary"`
		TenantID         string   `msgpack:"tenant_id"`
	}
	if err := msgpack.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("unmarshal watcher event: %w", err)
	}
	// For each watcher, resolve their email and send notification
	for _, watcherID := range event.WatcherIDs {
		_, _ = s.Send(ctx, event.TenantID, map[string]interface{}{
			"recipient":  watcherID, // In production, resolve user email via identity-service (CSC-012)
			"event_type": "watcher_notification",
			"variables": map[string]interface{}{
				"IncidentID":   event.IncidentID,
				"EventSummary": event.EventSummary,
			},
		})
	}
	return nil
}

// HandleEscalationEvent processes escalation triggered events (CSC-008).
func (s *EmailDeliveryService) HandleEscalationEvent(ctx context.Context, data []byte) error {
	var event struct {
		RuleID       string `msgpack:"rule_id"`
		IncidentID   string `msgpack:"incident_id"`
		LevelOrder   int    `msgpack:"level_order"`
		ActionType   string `msgpack:"action_type"`
		ActionTarget string `msgpack:"action_target"`
		TenantID     string `msgpack:"tenant_id"`
	}
	if err := msgpack.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("unmarshal escalation event: %w", err)
	}
	if event.TenantID == "" {
		return nil
	}
	// Send escalation notification email
	_, err := s.Send(ctx, event.TenantID, map[string]interface{}{
		"recipient":  event.ActionTarget,
		"event_type": "escalation_triggered",
		"variables": map[string]interface{}{
			"IncidentID":  event.IncidentID,
			"LevelOrder":  event.LevelOrder,
			"ActionType":  event.ActionType,
			"RuleID":      event.RuleID,
		},
	})
	return err
}

func (s *EmailDeliveryService) publishEvent(ctx context.Context, tenantID, action string, payload interface{}) {
	subject := natspkg.BuildEventSubject(tenantID, "notification", "email", action)
	_ = s.pub.PublishEvent(ctx, subject, &natspkg.NATSEvent{
		EventID:   uuid.New().String(),
		EventType: fmt.Sprintf("notification.email.%s", action),
		TenantID:  tenantID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Payload:   payload,
	})
}

type smtpConfig struct {
	Host      string
	Port      int
	Username  string
	Password  string
	FromEmail string
	UseTLS    bool
}

func extractSMTPConfig(data []byte) *smtpConfig {
	var res dal.Result
	if err := msgpack.Unmarshal(data, &res); err != nil || res.Total == 0 {
		return nil
	}
	cfg := &smtpConfig{}
	for i, col := range res.Columns {
		if len(res.Rows) == 0 || i >= len(res.Rows[0]) {
			continue
		}
		v := res.Rows[0][i]
		switch col {
		case "host":
			cfg.Host, _ = v.(string)
		case "port":
			cfg.Port = toInt(v)
		case "username":
			cfg.Username, _ = v.(string)
		case "password":
			cfg.Password, _ = v.(string)
		case "from_email":
			cfg.FromEmail, _ = v.(string)
		case "use_tls":
			cfg.UseTLS, _ = v.(bool)
		}
	}
	if cfg.Host == "" {
		return nil
	}
	return cfg
}

type emailTemplate struct {
	Subject  string
	BodyHTML string
}

func extractTemplate(data []byte) *emailTemplate {
	var res dal.Result
	if err := msgpack.Unmarshal(data, &res); err != nil || res.Total == 0 {
		return nil
	}
	tmpl := &emailTemplate{}
	for i, col := range res.Columns {
		if len(res.Rows) == 0 || i >= len(res.Rows[0]) {
			continue
		}
		v := res.Rows[0][i]
		switch col {
		case "subject":
			tmpl.Subject, _ = v.(string)
		case "body_html":
			tmpl.BodyHTML, _ = v.(string)
		}
	}
	return tmpl
}

func renderTemplate(tmplStr string, vars map[string]interface{}) string {
	if tmplStr == "" || vars == nil {
		return tmplStr
	}
	t, err := template.New("email").Parse(tmplStr)
	if err != nil {
		return tmplStr
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, vars); err != nil {
		return tmplStr
	}
	return buf.String()
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int8:
		return int(n)
	case int16:
		return int(n)
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint8:
		return int(n)
	case uint16:
		return int(n)
	case uint32:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	case float32:
		return int(n)
	default:
		return 0
	}
}
