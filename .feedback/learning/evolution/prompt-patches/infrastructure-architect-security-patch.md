<!-- Source: Arch-retro run a1b2c3d4: 3 HIGH security findings (TLS, session TTL, AES key), 3rd consecutive low score -->
<!-- Confidence: high -->
<!-- Run: feedback-run-2 -->
<!-- Target: .claude/agents/infrastructure-architect.md | Append to: ## Learned Patterns -->

## Learned Patterns

### Security Posture Checklist (from feedback-run-2)
Before marking infrastructure design complete, verify these security items are documented:
1. **TLS configuration per environment** -- dev (self-signed OK), staging (Let's Encrypt), prod (ACM certificates). Specify which connections are encrypted (service-to-DB, service-to-NATS, service-to-Redis, ingress)
2. **Session TTL and token expiry** -- Access token TTL, refresh token TTL, session inactivity timeout, absolute session lifetime
3. **Encryption key management** -- AES key generation, rotation schedule, storage (AWS KMS vs env vars), key versioning for re-encryption
4. **Secret injection** -- How secrets reach pods (Kubernetes Secrets, AWS Secrets Manager, sealed-secrets). No hardcoded credentials in manifests

The operational readiness checklist from run 4f5f5de0 addressed deployment and DR gaps but not security posture. Infrastructure-architect has scored below design-agent peers for 3 consecutive runs, driven by security documentation gaps. This checklist targets the remaining HIGH findings.
