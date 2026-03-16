# Epic

## Epic Identification

**Epic ID:** EP-FND-07
**Epic Name:** Account & Branding
**PRD Reference:** PRD-FND (Platform Foundation) v1.1

---

## Purpose

This epic delivers the platform's account identity, visual branding, and locale preferences — the configuration layer that ensures every downstream consumer (email templates, support portal, agent UI) renders consistently branded, locale-aware content from day one.

It implements PRD capability C7 (Account & Branding): configure account name, logo, and primary color; set account-wide timezone and date format defaults; expose branding and locale data for consumption across the platform.

Without this epic, email templates render without branding, the support portal has no visual identity, and date/time values display in an unlocalized default format.

---

## Scope Boundaries

### In Scope

- Account name configuration
- Account logo upload and storage
- Primary brand color configuration
- Account-wide timezone preference with locale-based default detection
- Account-wide date format preference with locale-based default detection
- Sensible defaults that work before admin configures anything (detected locale with UTC fallback)
- Exposing branding and locale data for consumption by email infrastructure, support portal, and UI

---

### Out of Scope

- Full theme engine — no secondary colors, custom fonts, favicon, or layout customization (PRD out of scope: "basic branding only")
- Multi-brand or white-labeling — single account identity only
- User-level locale overrides — timezone and date format are account-wide only
- Multi-tenant account switching — single-tenant prototype
- Custom CSS or advanced styling — primary color applied to key brand elements only

---

## Personas & Actors

- **Platform Admin** (primary) — configures account name, logo, color, timezone, and date format
- **All Users** (indirect consumer) — experience branding in portal, email, and UI; experience locale in all date/time displays
- **System** — detects admin locale for pre-filling defaults; applies branding and locale across platform displays

---

## Key Design Decisions

| Decision | Options Considered | Chosen Approach | Rationale |
|---|---|---|---|
| Branding scope for prototype | A) Full theme (colors, fonts, favicon, layout); B) Minimal (name, logo, primary color only) | B) Minimal branding | PRD constrains to "basic branding only." Name + logo + primary color are sufficient for email templates and portal branding. Avoids over-engineering for prototype. |
| Locale scope | A) Per-user timezone and date format; B) Account-wide only | B) Account-wide only | PRD specifies "account-wide defaults." Per-user overrides add complexity without prototype value. Single-tenant deployments typically operate in one timezone. |
| Locale defaults | A) Hardcoded UTC + ISO 8601; B) Detect from admin's browser and pre-fill; C) Require manual configuration | B) Detect and pre-fill | Reduces setup friction. Most single-tenant deployments operate in one timezone matching the admin's locale. Admin can still override. Falls back to UTC + ISO 8601 if detection fails. |
| Default branding before admin configures | A) Blank/broken until admin sets up; B) Sensible defaults that work out of the box | B) Sensible defaults | Seed data principle — platform should be functional before admin configures branding. Default name = "ITSM Platform", no logo (graceful absence), default color = neutral. |

---

## Feature Overview

| Feature ID | Feature Name | Brief Description |
|---|---|---|
| FE-FND-07.1 | Account Identity & Branding | Configure and view account name, logo upload, and primary brand color |
| FE-FND-07.2 | Account Locale & Defaults | Set account-wide timezone and date format with locale-based default detection, apply across platform |

---

## Epic-Level User Journeys

### Journey 1: Platform Admin — Configure Account Identity

*Admin establishes the platform's visual identity during initial setup or adjusts it later.*

**Path:** FE-FND-07.1 (configure name, upload logo, set primary color) → Branding exposed → Consumed by email templates (EP-FND-06) and support portal (EP-FND-08)

**Actor variants:**
- *First-time setup:* Admin configures all three settings in one session. Before this, defaults are in place (default name, no logo, neutral color).
- *Later adjustment:* Admin updates a single setting (e.g., new logo after rebrand). Previously configured values are preserved. Change propagates to all consumers.

### Journey 2: Platform Admin — Set Locale Preferences

*Admin configures timezone and date format for the entire platform.*

**Path:** FE-FND-07.2 (locale auto-detected from admin's browser → pre-filled → admin accepts or overrides) → Locale applied → All date/time displays across platform reflect configured preferences

**Actor variants:**
- *Default accepted:* Admin opens locale settings, sees pre-detected timezone and date format, confirms without changes. Zero-friction setup.
- *Override needed:* Admin's browser locale doesn't match the organization's operating timezone (e.g., admin travels, org is in a different region). Admin selects the correct timezone and date format from available options.
- *Detection fails:* Browser doesn't expose locale or detection is unavailable. System falls back to UTC + ISO 8601. Admin selects correct values manually.

---

## Success Criteria

- Platform Admin can configure account name, upload a logo, and set a primary brand color, and these are reflected wherever branding is consumed
- Email templates rendered by the email infrastructure epic include the configured account branding (name, logo, color)
- The support portal displays the configured logo and primary color
- Date and time values across the platform respect the configured timezone and date format
- The platform is functional with sensible defaults before the admin configures any branding or locale settings
- Locale detection pre-fills timezone and date format correctly for the admin's context, reducing setup friction

---

## Dependencies & Constraints

**Dependencies:**

| Dependency | What this epic needs | Blocking |
|---|---|---|
| None | This epic has no upstream dependencies — it is in Phase A (bootstrap) | — |

**Constraints:**

- Single-tenant prototype — one account identity, no tenant-level branding isolation
- PRD constrains branding to "basic" — name, logo, primary color only
- Locale is account-wide — no per-user timezone or date format overrides

**Downstream consumers (not blocking this epic, but depend on it):**
- EP-FND-06 (Email Infrastructure) — uses branding in email template rendering
- EP-FND-08 (Support Portal) — inherits logo and primary color for portal shell

---

## Open Questions (Design Gate)

**Blocking (must resolve before feature elaboration):**
- None.

**Non-blocking (can resolve during feature elaboration):**
- What image formats and size limits should be supported for logo upload? (FE-FND-07.1)
- Should primary color accept hex input, a color picker, or both? (FE-FND-07.1)
- Which date format options to offer in the selection? Common options: DD/MM/YYYY, MM/DD/YYYY, YYYY-MM-DD, etc. (FE-FND-07.2)
- How does the platform display the logo's absence gracefully before admin uploads one? Text-only fallback using account name? (FE-FND-07.1)

---

## Epic Quality Checklist

- [x] Focuses on capability and outcome, not activities or implementation
- [x] Scope boundaries clearly separate this epic from adjacent epics
- [x] Features are shippable functional slices, not technical components
- [x] Success criteria describe observable outcomes, not pass/fail checks
- [x] Dependencies are at module/system level, not implementation level
- [x] Cross-references follow convention (feature IDs in Feature Overview; descriptive references elsewhere)
- [x] No story-level rules, limits, or acceptance criteria
- [x] Key design decisions documented with rationale and alternatives considered
- [x] User journeys trace all significant actor paths through this epic's scope
- [x] Open questions classified as blocking/non-blocking — no blocking questions remain

---

## Revision History

- **2026-03-01 -- v1.0 -- Product Lead --** Initial epic elaboration. 2 features (Account Identity & Branding, Account Locale & Defaults), 8 stories. Key decisions: minimal branding scope (name/logo/color), account-wide locale only, browser-based locale detection for pre-filling defaults with UTC fallback, sensible defaults before admin configures. No blocking open questions.
