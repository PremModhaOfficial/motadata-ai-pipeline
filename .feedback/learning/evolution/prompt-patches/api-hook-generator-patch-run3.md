<!-- Source: FE-retro runs #2+#3, project_dynamic_host_url.md memory note -->
<!-- Confidence: high -->
<!-- Run: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c -->

## Learned Patterns

### Environment-Variable-Only API Base URLs (MANDATORY)
When generating API hooks and client configurations:
- ALWAYS use `import.meta.env.VITE_API_URL` (or equivalent environment variable) for the API base URL
- NEVER hardcode IP addresses (e.g., `172.16.9.74`) or hostnames in generated code
- If a base URL appears hardcoded, replace it with the environment variable and log a WARNING in the decision log
- This applies to ALL `fetch()`, `axios()`, `createApiClient()`, and any HTTP client initialization

This was flagged as a memory note in run #2 (`project_dynamic_host_url.md`) and appeared again in run #3. The secret-scan guardrail catches it but agents must prevent it at generation time.

Source: api-hook-generator hardcoded IP in runs #2 and #3; guardrail secret-scan FAIL
