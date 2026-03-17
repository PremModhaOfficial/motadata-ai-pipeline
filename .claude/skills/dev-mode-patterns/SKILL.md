---
name: dev-mode-patterns
description: >
  Dev-mode fallback patterns for Go microservices with external dependencies.
  Covers AUTH_MODE env var for Cognito bypass, dev encryption keys, SMTP
  dev config with MailHog, OTel dev exporters, and startup validation that
  distinguishes dev vs production requirements.
  Keywords: dev mode, local development, Cognito bypass, AUTH_MODE,
  encryption key, MailHog, docker-compose, env var, fallback, startup.
---

# Dev-Mode Patterns

Every microservice MUST start successfully in a local Docker Compose
environment without requiring external cloud infrastructure (AWS Cognito,
SES, real TLS certs, etc.).

## When to Activate
- When generating service configuration (`internal/config/config.go`)
- When generating auth middleware or JWT validation
- When generating encryption/secrets handling
- When generating docker-compose.yml or .env files
- When reviewing services for local dev readiness
- Used by: code-generator, deployment-generator, sdk-implementor, build-config-generator

## Core Principle

**Never fail startup for missing external config in dev mode.**

Every external dependency MUST have a corresponding `*_MODE` environment
variable that controls whether the real or dev implementation is used.

## AUTH_MODE Pattern

```go
// config.go
type AuthConfig struct {
    Mode            string `env:"AUTH_MODE" envDefault:"production"` // "dev" or "production"
    CognitoIssuerURL string `env:"COGNITO_ISSUER_URL"`
    CognitoClientID  string `env:"COGNITO_CLIENT_ID"`
}

func (c *AuthConfig) Validate() error {
    if c.Mode == "production" {
        if c.CognitoIssuerURL == "" {
            return fmt.Errorf("COGNITO_ISSUER_URL is required when AUTH_MODE=production")
        }
        if c.CognitoClientID == "" {
            return fmt.Errorf("COGNITO_CLIENT_ID is required when AUTH_MODE=production")
        }
    }
    // In dev mode, Cognito config is optional
    return nil
}
```

### Dev Auth Validator

```go
// DevValidator accepts any token in dev mode
type DevValidator struct{}

func (d *DevValidator) ValidateToken(ctx context.Context, token string) (*Claims, error) {
    // Support "dev:<tenant_id>:<user_id>" format for custom claims
    if strings.HasPrefix(token, "dev:") {
        parts := strings.SplitN(token, ":", 3)
        if len(parts) == 3 {
            return &Claims{
                TenantID: uuid.MustParse(parts[1]),
                UserID:   uuid.MustParse(parts[2]),
                Roles:    []string{"admin"},
            }, nil
        }
    }
    // Default dev claims
    return &Claims{
        TenantID: uuid.MustParse("00000000-0000-0000-0000-000000000001"),
        UserID:   uuid.MustParse("00000000-0000-0000-0000-000000000001"),
        Roles:    []string{"admin"},
    }, nil
}
```

### Wiring (DI)

```go
var tokenValidator auth.TokenValidator
if cfg.Auth.Mode == "dev" {
    log.Warn("Running in dev auth mode — all requests are authorized")
    tokenValidator = &auth.DevValidator{}
} else {
    tokenValidator, err = auth.NewCognitoValidator(cfg.Auth.CognitoIssuerURL, cfg.Auth.CognitoClientID)
    if err != nil {
        return fmt.Errorf("creating cognito validator: %w", err)
    }
}
```

## ENCRYPTION_KEY Pattern

```go
type SecurityConfig struct {
    EncryptionKey string `env:"ENCRYPTION_KEY"` // hex-encoded 32-byte AES-256 key
    Mode          string `env:"AUTH_MODE" envDefault:"production"`
}

func (c *SecurityConfig) Validate() error {
    if c.EncryptionKey == "" {
        if c.Mode == "dev" {
            // Use a deterministic dev key (NOT for production)
            c.EncryptionKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
            return nil
        }
        return fmt.Errorf("ENCRYPTION_KEY is required when AUTH_MODE=production")
    }
    // Validate hex-encoded 32-byte key
    if len(c.EncryptionKey) != 64 {
        return fmt.Errorf("ENCRYPTION_KEY must be 64 hex characters (32 bytes)")
    }
    return nil
}
```

## SMTP Pattern (MailHog for Dev)

```go
type SMTPConfig struct {
    Host     string `env:"SMTP_HOST" envDefault:"localhost"`
    Port     int    `env:"SMTP_PORT" envDefault:"1025"`  // MailHog default
    Username string `env:"SMTP_USERNAME"`
    Password string `env:"SMTP_PASSWORD"`
    UseTLS   bool   `env:"SMTP_USE_TLS" envDefault:"false"`
}
```

In dev mode, MailHog captures all emails at `http://localhost:8025`.

## OTel Pattern

```go
type OTelConfig struct {
    Exporter string `env:"OTEL_EXPORTER" envDefault:"none"` // "otlp", "stdout", "none"
    Endpoint string `env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
}
```

When `OTEL_EXPORTER=none`, use a no-op tracer/meter provider. This avoids
requiring a running Jaeger/Prometheus in dev.

**Avoid `resource.Merge(resource.Default(), ...)`** — this causes schema URL
conflicts when transitive OTel SDK dependencies have different versions.
Use `resource.New(ctx, ...)` with explicit attributes instead.

## Docker Compose Dev Defaults

```yaml
services:
  api-gateway:
    environment:
      AUTH_MODE: dev
      DATABASE_URL: postgres://postgres:postgres@postgres:5432/platform_control?sslmode=disable
      NATS_URL: nats://nats:4222
      LOG_LEVEL: debug
      OTEL_EXPORTER: none

  notification-service:
    environment:
      AUTH_MODE: dev
      ENCRYPTION_KEY: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
      SMTP_HOST: mailhog
      SMTP_PORT: 1025
      SMTP_USE_TLS: "false"
      DATABASE_URL: postgres://postgres:postgres@postgres:5432/platform_control?sslmode=disable
      NATS_URL: nats://nats:4222
      OTEL_EXPORTER: none
```

## Checklist

Before marking a service implementation complete:
1. [ ] Service starts with `AUTH_MODE=dev` (no Cognito required)
2. [ ] All encryption keys have dev fallbacks
3. [ ] SMTP defaults to MailHog (localhost:1025)
4. [ ] OTel can be disabled (`OTEL_EXPORTER=none`)
5. [ ] Database URL has a reasonable default
6. [ ] NATS URL has a reasonable default
7. [ ] `docker compose up` starts the service without errors
8. [ ] No env var causes a fatal startup error in dev mode
