<!-- Prompt Patch | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a | Generated: 2026-03-11T15:30:00Z -->
<!-- Target: .claude/agents/api-designer.md | Append to: ## Learned Patterns (new section after ## Skills) -->
<!-- Safety: AUTO-APPLY (both findings appeared in 2+ reviews) -->

## Learned Patterns

### OPA Enforcement Point Mapping (from run 4f5f5de0)
For every mutating REST endpoint (POST, PUT, DELETE), document the OPA authorization requirement: who can call it, what policy guards it, and the self-service vs admin boundary. Include an endpoint-to-policy mapping table as a mandatory output alongside OpenAPI specs. Missing OPA enforcement point mapping was a CRITICAL security finding (F-02) flagged by 3 of 5 reviewers (security-architect, tech-lead, CTO).

### JWT Token Lifecycle Documentation (from run 4f5f5de0)
When designing authentication APIs, explicitly document: (a) token storage mechanism on the client (httpOnly/Secure cookies vs localStorage, with rationale), (b) refresh token flow with rotation strategy, (c) token revocation strategy and its interaction with stateless JWT validation (e.g., does every request require server-side session check, or is there a grace period?). Undocumented JWT lifecycle was a CRITICAL finding (F-01) flagged by 2 of 5 reviewers (security-architect, tech-lead).
