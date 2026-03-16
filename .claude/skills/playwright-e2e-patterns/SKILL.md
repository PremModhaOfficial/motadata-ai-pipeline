---
name: playwright-e2e-patterns
description: Playwright end-to-end testing patterns for the Motadata frontend. Covers project config, Page Object Model, test generation from user story test scenarios, authentication fixtures, multi-browser testing, visual regression, network mocking, accessibility assertions, and CI integration. Use when generating E2E tests or configuring Playwright.
---

# Playwright E2E Patterns

End-to-end testing for critical user flows derived from user story test scenarios.

## When to Activate

- When generating E2E tests from user story test scenarios
- When configuring Playwright for the project
- When creating Page Object Model classes
- When testing auth flows, form submissions, or navigation
- When setting up CI pipeline for E2E tests
- Used by: frontend-test-generator, e2e-runner

## Playwright Configuration

```typescript
// playwright.config.ts
import { defineConfig, devices } from '@playwright/test'

export default defineConfig({
  testDir: './e2e',
  outputDir: './e2e/results',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: [
    ['html', { outputFolder: 'e2e/report' }],
    ['list'],
    ...(process.env.CI ? [['github' as const]] : []),
  ],
  use: {
    baseURL: process.env.BASE_URL ?? 'http://localhost:5173',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure',
  },
  projects: [
    { name: 'setup', testMatch: /.*\.setup\.ts/ },
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
      dependencies: ['setup'],
    },
    {
      name: 'firefox',
      use: { ...devices['Desktop Firefox'] },
      dependencies: ['setup'],
    },
    {
      name: 'webkit',
      use: { ...devices['Desktop Safari'] },
      dependencies: ['setup'],
    },
    {
      name: 'mobile-chrome',
      use: { ...devices['Pixel 5'] },
      dependencies: ['setup'],
    },
  ],
  webServer: {
    command: 'npm run dev',
    url: 'http://localhost:5173',
    reuseExistingServer: !process.env.CI,
  },
})
```

## Directory Structure

```text
e2e/
  ├── auth/                     # Auth flow tests
  │   ├── entry-page.spec.ts
  │   └── login.spec.ts
  ├── users/                    # Feature tests
  │   ├── user-list.spec.ts
  │   └── create-user.spec.ts
  ├── pages/                    # Page Object Models
  │   ├── entry.page.ts
  │   ├── login.page.ts
  │   └── users-list.page.ts
  ├── fixtures/                 # Test fixtures
  │   └── auth.fixture.ts
  ├── results/                  # Test artifacts (gitignored)
  ├── report/                   # HTML report (gitignored)
  └── global-setup.ts           # Global setup
```

## Page Object Model

```typescript
// e2e/pages/entry.page.ts
import { type Page, type Locator, expect } from '@playwright/test'

class EntryPage {
  readonly page: Page
  readonly emailInput: Locator
  readonly continueButton: Locator
  readonly errorMessage: Locator
  readonly oauthGoogleButton: Locator
  readonly oauthMicrosoftButton: Locator

  constructor(page: Page) {
    this.page = page
    this.emailInput = page.getByPlaceholder('Enter your email')
    this.continueButton = page.getByRole('button', { name: /continue/i })
    this.errorMessage = page.getByRole('alert')
    this.oauthGoogleButton = page.getByRole('button', { name: /google/i })
    this.oauthMicrosoftButton = page.getByRole('button', { name: /microsoft/i })
  }

  async goto(): Promise<void> {
    await this.page.goto('/auth/entry')
  }

  async enterEmail(email: string): Promise<void> {
    await this.emailInput.fill(email)
  }

  async submit(): Promise<void> {
    await this.continueButton.click()
  }

  async submitEmail(email: string): Promise<void> {
    await this.enterEmail(email)
    await this.submit()
  }

  async expectErrorMessage(message: string): Promise<void> {
    await expect(this.errorMessage).toHaveText(message)
  }

  async expectNavigatedToLogin(): Promise<void> {
    await expect(this.page).toHaveURL(/\/auth\/login/)
  }
}

export { EntryPage }
```

## Auth Fixture (Reusable Login State)

```typescript
// e2e/fixtures/auth.fixture.ts
import { test as base, type Page } from '@playwright/test'

interface AuthFixtures {
  authenticatedPage: Page
}

const test = base.extend<AuthFixtures>({
  authenticatedPage: async ({ page }, use) => {
    // Login via API (faster than UI login for setup)
    const response = await page.request.post('/api/v1/auth/login', {
      data: { email: 'test@example.com', password: 'TestPassword1!' },
    })
    const { token } = await response.json()

    // Set auth cookie/header
    await page.context().addCookies([
      {
        name: 'auth_token',
        value: token,
        domain: 'localhost',
        path: '/',
      },
    ])

    await use(page)
  },
})

export { test }
export { expect } from '@playwright/test'
```

## Test From User Story Scenarios

```typescript
// e2e/auth/entry-page.spec.ts
import { test, expect } from '@playwright/test'
import { EntryPage } from '../pages/entry.page'

// [traces-to: US-TM-01.1.01]
test.describe('Entry Page — Email Submission', () => {
  let entryPage: EntryPage

  test.beforeEach(async ({ page }) => {
    entryPage = new EntryPage(page)
    await entryPage.goto()
  })

  // Main Flow: MF-01 - Existing user with email
  test('should navigate to login page with valid existing email', async () => {
    await entryPage.submitEmail('existing@company.com')
    await entryPage.expectNavigatedToLogin()
  })

  // Alternate Flow: AF-01 - New user
  test('should navigate to signup when email is not registered', async () => {
    await entryPage.submitEmail('new@company.com')
    await expect(entryPage.page).toHaveURL(/\/auth\/signup/)
  })

  // Failure Flow: FF-01 - Empty email
  test('should show error when email is empty', async () => {
    await entryPage.submit()
    await entryPage.expectErrorMessage('Email is required')
  })

  // Failure Flow: FF-02 - Invalid email format
  test('should show error for invalid email format', async ({ page }) => {
    await entryPage.submitEmail('not-an-email')
    await entryPage.expectErrorMessage('Enter a valid email address')
  })

  // Edge Case: EC-01 - Email with spaces (trimmed)
  test('should trim spaces from email input', async () => {
    await entryPage.submitEmail('  test@example.com  ')
    await entryPage.expectNavigatedToLogin()
  })
})
```

## Network Mocking

```typescript
test('should show server error banner on API failure', async ({ page }) => {
  // Mock API to return 500
  await page.route('**/api/v1/auth/check-email', (route) =>
    route.fulfill({
      status: 500,
      contentType: 'application/json',
      body: JSON.stringify({ data: null, error: { code: 'INTERNAL', message: 'Server error' } }),
    })
  )

  const entryPage = new EntryPage(page)
  await entryPage.goto()
  await entryPage.submitEmail('test@example.com')

  await expect(page.getByRole('alert')).toContainText('Server error')
})
```

## Accessibility Testing in E2E

```typescript
import AxeBuilder from '@axe-core/playwright'

test('entry page should have no accessibility violations', async ({ page }) => {
  const entryPage = new EntryPage(page)
  await entryPage.goto()

  const results = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa'])
    .analyze()

  expect(results.violations).toEqual([])
})
```

## Visual Regression

```typescript
test('entry page should match visual snapshot', async ({ page }) => {
  const entryPage = new EntryPage(page)
  await entryPage.goto()

  // Wait for fonts and images to load
  await page.waitForLoadState('networkidle')

  await expect(page).toHaveScreenshot('entry-page.png', {
    maxDiffPixelRatio: 0.01,
  })
})
```

## Test Naming Convention

```text
File:  {feature}-{page-or-flow}.spec.ts
       entry-page.spec.ts
       user-list.spec.ts
       create-user.spec.ts

Test:  describe('{Page/Feature} — {Scenario Group}')
       test('should {expected behavior} when {condition}')
```

## Best Practices

- Always use Page Object Model — never write selectors directly in tests
- Use `getByRole`, `getByLabel`, `getByPlaceholder` — avoid `data-testid` unless necessary
- Every spec file must have `// [traces-to: US-XXX]` comment linking to user story
- Use API calls for test setup (faster than UI clicks)
- Network mock only when testing error states — prefer real API for happy paths
- Keep tests independent — no shared state between test blocks
- Use `test.describe.serial()` only when tests MUST run in order

## Anti-Patterns

```typescript
// NEVER: Hardcode waits
await page.waitForTimeout(3000)  // BAD — flaky
await expect(page.getByText('Done')).toBeVisible()  // GOOD — auto-wait

// NEVER: Use CSS selectors
page.locator('.mdt-btn-primary')  // BAD — brittle
page.getByRole('button', { name: /continue/i })  // GOOD — accessible

// NEVER: Write selectors directly in test files
await page.locator('#email').fill('test@test.com')  // BAD
await entryPage.enterEmail('test@test.com')  // GOOD — Page Object Model

// NEVER: Skip cleanup between tests
// Playwright handles this via context isolation per test

// NEVER: Test implementation details
await expect(page.locator('[data-state="open"]')).toBeVisible()  // BAD
await expect(page.getByRole('dialog')).toBeVisible()  // GOOD
```

## Common Mistakes

1. **Using hardcoded waits** — `page.waitForTimeout(3000)` creates flaky tests that are either too slow or still fail. Use Playwright's built-in auto-waiting: `await expect(page.getByText('Done')).toBeVisible()` waits automatically until the element appears.

2. **Writing selectors directly in test files** — All selectors belong in Page Object Model classes. Writing `page.getByPlaceholder('Enter email')` in spec files creates duplication. When the placeholder changes, you must update every test file instead of one POM.

3. **Missing `[traces-to: US-XXX]` comment** — Every E2E spec file must link back to its user story. Without this comment, there's no way to verify requirement coverage or know which user story a failing test validates.

4. **Using CSS selectors instead of accessible locators** — `page.locator('.mdt-btn-primary')` breaks when classes change. Use `page.getByRole('button', { name: /continue/i })` which is resilient to styling changes and verifies accessibility.

5. **Testing UI flows for setup instead of using API calls** — Logging in through the UI for every test is slow and fragile. Use API-based fixtures (`page.request.post('/api/v1/auth/login')`) for test setup and reserve UI interaction for the flow being tested.
