---
name: frontend-security-patterns
description: Frontend security patterns for the Motadata SaaS application. Covers XSS prevention, Content Security Policy, auth token handling (HttpOnly cookies, memory-only access tokens), sensitive data in state, input sanitization, secure headers, iframe protection, and OWASP frontend top 10. Use when generating components that handle user input, authentication, or sensitive data.
---

# Frontend Security Patterns

Security-first patterns for all frontend code in the Motadata platform.

## When to Activate

- When handling user input (forms, search, URL params)
- When implementing auth token storage and transmission
- When rendering dynamic content or user-generated content
- When configuring CSP headers or security-related HTTP headers
- When reviewing code for security vulnerabilities
- Used by: frontend-code-reviewer, websocket-handler, form-generator

## Auth Token Handling (CRITICAL)

### Token Storage Rules

| Token | Storage | Why |
| --- | --- | --- |
| Access Token (JWT) | In-memory variable only | Prevents XSS theft; lost on tab close (acceptable) |
| Refresh Token | HttpOnly, Secure, SameSite=Strict cookie | Not accessible to JS; auto-sent on requests |
| CSRF Token | Meta tag + request header | Double-submit cookie pattern |

```typescript
// src/frontend/services/auth-store.ts

// Access token lives ONLY in memory — never localStorage, sessionStorage, or cookies
let accessToken: string | null = null

function setAccessToken(token: string | null): void {
  accessToken = token
}

function getAccessToken(): string | null {
  return accessToken
}

function isTokenExpired(token: string): boolean {
  try {
    const payload = JSON.parse(atob(token.split('.')[1]!))
    return payload.exp * 1000 < Date.now()
  } catch {
    return true
  }
}

function clearAuth(): void {
  accessToken = null
  // Refresh token cookie is cleared by backend via Set-Cookie with maxAge=0
}

export { setAccessToken, getAccessToken, isTokenExpired, clearAuth }
```

### API Client with Token Injection

```typescript
// src/frontend/services/api-client.ts
import axios from 'axios'
import { getAccessToken, setAccessToken, clearAuth } from './auth-store'

const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
  withCredentials: true,  // Sends HttpOnly refresh token cookie
})

// Inject access token on every request
apiClient.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Handle 401 — attempt token refresh
let isRefreshing = false
let refreshQueue: Array<(token: string) => void> = []

apiClient.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config

    if (error.response?.status === 401 && !originalRequest._retry) {
      if (isRefreshing) {
        // Queue the request until refresh completes
        return new Promise((resolve) => {
          refreshQueue.push((newToken) => {
            originalRequest.headers.Authorization = `Bearer ${newToken}`
            resolve(apiClient(originalRequest))
          })
        })
      }

      originalRequest._retry = true
      isRefreshing = true

      try {
        // Refresh token sent via HttpOnly cookie automatically
        const { data } = await apiClient.post('/api/v1/auth/refresh')
        const newToken = data.access_token
        setAccessToken(newToken)

        // Retry queued requests
        refreshQueue.forEach((cb) => cb(newToken))
        refreshQueue = []

        originalRequest.headers.Authorization = `Bearer ${newToken}`
        return apiClient(originalRequest)
      } catch {
        clearAuth()
        window.location.href = '/auth/entry'
        return Promise.reject(error)
      } finally {
        isRefreshing = false
      }
    }

    return Promise.reject(error)
  }
)

export { apiClient }
```

## XSS Prevention

### Rule 1: Never Use dangerouslySetInnerHTML

```typescript
// NEVER — unless content is from a trusted, sanitized source
<div dangerouslySetInnerHTML={{ __html: userContent }} />  // BAD

// If absolutely necessary (e.g., rich text from backend):
import DOMPurify from 'dompurify'
<div dangerouslySetInnerHTML={{ __html: DOMPurify.sanitize(trustedContent) }} />
```

### Rule 2: React Auto-Escapes JSX — Don't Bypass It

```typescript
// SAFE — React escapes this automatically
<p>{user.name}</p>                    // If name is "<script>alert(1)</script>", it renders as text
<input value={user.name} />           // Safe — attribute value is escaped

// UNSAFE — bypasses React's escaping
document.getElementById('x').innerHTML = user.name  // BAD — direct DOM manipulation
```

### Rule 3: Sanitize URL Inputs

```typescript
// DANGEROUS — user-controlled href can be javascript: protocol
<a href={userProvidedUrl}>Link</a>  // BAD if url is "javascript:alert(1)"

// SAFE — validate protocol
function isSafeUrl(url: string): boolean {
  try {
    const parsed = new URL(url)
    return ['http:', 'https:', 'mailto:'].includes(parsed.protocol)
  } catch {
    return false
  }
}

<a href={isSafeUrl(url) ? url : '#'}>Link</a>
```

## Input Sanitization

### At System Boundaries Only

```typescript
// Validate and sanitize at form submission (system boundary)
const schema = z.object({
  name: z.string()
    .trim()
    .min(1)
    .max(100)
    .regex(/^[a-zA-Z\s'-]+$/),  // Whitelist allowed characters

  email: z.string()
    .trim()
    .toLowerCase()
    .email(),

  description: z.string()
    .trim()
    .max(500),
    // Note: Don't strip HTML tags here — let the backend handle storage sanitization
    // React will auto-escape when rendering
})
```

## Sensitive Data Rules

```typescript
// NEVER: Log sensitive data
console.log('Token:', accessToken)              // BAD
console.log('Password:', formData.password)      // BAD

// NEVER: Store sensitive data in Redux
dispatch(setToken(jwt))                          // BAD — use auth-store
dispatch(setPassword(password))                  // BAD — never store passwords

// NEVER: Store sensitive data in DuckDB
await db.execute(`INSERT INTO ... VALUES ('${token}')`)  // BAD

// NEVER: Include sensitive data in error messages
throw new Error(`Login failed for ${email} with password ${password}`)  // BAD
throw new Error('Login failed. Please check your credentials.')           // GOOD

// NEVER: Store sensitive data in URL params
navigate(`/reset?token=${resetToken}`)           // BAD — visible in history
// GOOD — use POST body or URL fragment (not logged by servers)
```

## Content Security Policy

```typescript
// Recommended CSP headers (configured on backend/CDN, not in frontend code)
// Frontend should work within these constraints:

// script-src 'self'           — No inline scripts, no eval()
// style-src 'self' 'unsafe-inline'  — Tailwind needs inline styles
// img-src 'self' data: https:  — Allow data URIs for icons
// connect-src 'self' wss://*   — Allow API and WebSocket
// frame-ancestors 'none'       — Prevent clickjacking
// form-action 'self'           — Forms submit only to same origin
```

## Iframe Protection

```typescript
// NEVER: Embed untrusted content in iframes without sandbox
<iframe src={untrustedUrl} />  // BAD

// If iframes are needed (e.g., embedded content):
<iframe
  src={trustedUrl}
  sandbox="allow-scripts allow-same-origin"
  referrerPolicy="no-referrer"
  title="Embedded content description"
/>
```

## Security Checklist (Per Component)

- [ ] No `dangerouslySetInnerHTML` without DOMPurify
- [ ] No direct DOM manipulation (`innerHTML`, `outerHTML`)
- [ ] All user inputs validated with Zod schema
- [ ] URLs validated for safe protocols before use in `href`
- [ ] No sensitive data in console.log, error messages, or URL params
- [ ] No tokens or passwords stored in Redux, DuckDB, or localStorage
- [ ] Access token in memory only; refresh token in HttpOnly cookie
- [ ] Forms use `noValidate` and server-side validation as backup
- [ ] No `eval()`, `new Function()`, or `setTimeout(string)`
- [ ] Event handlers don't expose internal state in DOM attributes

## Anti-Patterns

```typescript
// NEVER: Use localStorage/sessionStorage for tokens
localStorage.setItem('token', jwt)  // BAD — accessible to XSS

// NEVER: Trust URL parameters without validation
const id = new URLSearchParams(location.search).get('id')
fetch(`/api/users/${id}`)  // BAD — id could be "../admin"
// GOOD:
const id = z.string().uuid().parse(rawId)

// NEVER: Use eval or equivalent
eval(userInput)  // BAD
new Function(userInput)()  // BAD
setTimeout(userInput, 100)  // BAD (string overload)

// NEVER: Disable CORS for convenience
// CORS is configured on the backend — frontend should never bypass it
```

## Common Mistakes

1. **Storing tokens in `localStorage` or `sessionStorage`** — Both are accessible to any JavaScript running on the page, making tokens vulnerable to XSS theft. Access tokens must be in-memory only; refresh tokens in HttpOnly cookies.

2. **Using `dangerouslySetInnerHTML` without DOMPurify** — React's auto-escaping only works for JSX expressions. `dangerouslySetInnerHTML` bypasses it completely. If you must render HTML, always sanitize with `DOMPurify.sanitize()` first. This is a code review BLOCKER.

3. **Logging sensitive data in `console.log`** — Tokens, passwords, and PII in console output are visible in browser DevTools and may be captured by monitoring tools. Never log authentication data or user credentials, even during development.

4. **Trusting URL parameters without validation** — URL params like `?id=../admin` can be used for path traversal or injection. Always validate URL parameters with Zod schemas before using them in API calls or routing logic.

5. **Using `eval()` or string-based `setTimeout`** — `eval(userInput)`, `new Function(userInput)`, and `setTimeout(stringCode, ms)` execute arbitrary JavaScript. These are XSS vectors and are blocked by strict CSP policies. Never use them.
