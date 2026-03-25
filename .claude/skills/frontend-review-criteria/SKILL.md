---
name: frontend-review-criteria
description: Review checklist and criteria for Wave 5 frontend review agents. Covers design fidelity scoring, performance review, accessibility audit, code quality checks, React idioms, data layer discipline, security review, and i18n compliance. Used by simulated-ux-reviewer and simulated-frontend-lead to produce standardized review reports.
---

# Frontend Review Criteria

Standardized review criteria for Wave 5 frontend review agents.

## When to Activate

- When performing design fidelity review (simulated-ux-reviewer)
- When performing code quality review (simulated-frontend-lead)
- When running the frontend-code-reviewer agent (Wave 4)
- When the a11y-auditor performs accessibility audits
- Used by: simulated-ux-reviewer, simulated-frontend-lead, frontend-code-reviewer, a11y-auditor

## Review Output Format

All reviews write to `docs/frontend/reviews/` with this format:

```markdown
# Review: {Agent Name}
<!-- Generated: ISO-8601 | Run: run_id | Story: US-XXX -->

## Verdict: APPROVE | APPROVE_WITH_CONDITIONS | REQUEST_CHANGES | BLOCK

## Summary
1-3 sentences summarizing overall quality.

## Findings

### BLOCKER (must fix before merge)
- [ ] Finding description — file:line — Impact

### HIGH (should fix before merge)
- [ ] Finding description — file:line — Impact

### MEDIUM (fix in next iteration)
- [ ] Finding description — file:line — Impact

### LOW (suggestion)
- [ ] Finding description — file:line — Impact

## Scores
| Category | Score | Notes |
| --- | --- | --- |
| Design Fidelity | X/10 | |
| Accessibility | X/10 | |
| Performance | X/10 | |
| Code Quality | X/10 | |
| Security | X/10 | |
| i18n Compliance | X/10 | |
| **Overall** | **X/10** | |

## Verdict Rules
- Any BLOCKER → BLOCK
- 3+ HIGH → REQUEST_CHANGES
- 1-2 HIGH → APPROVE_WITH_CONDITIONS
- 0 HIGH → APPROVE
```

## 1. Design Fidelity Criteria (simulated-ux-reviewer)

| Check | Severity | What to Verify |
| --- | --- | --- |
| Layout matches Figma | BLOCKER | Spacing, alignment, grid structure matches design |
| Color tokens correct | HIGH | Using semantic tokens, not hardcoded colors |
| Typography matches | HIGH | Font size, weight, line-height per design |
| Responsive behavior | HIGH | Mobile/tablet/desktop breakpoints work correctly |
| Dark mode support | HIGH | All components render correctly in dark theme |
| Interactive states | MEDIUM | Hover, focus, active, disabled states match design |
| Animation/transitions | LOW | Transitions present as designed (200ms ease-out default) |
| Icon usage | LOW | Correct icons from design, proper sizing |

### Scoring (Design Fidelity)

```text
10/10 — Pixel-perfect match to Figma at all breakpoints
8-9   — Minor spacing/typography differences (<4px)
6-7   — Noticeable layout differences, missing responsive behavior
4-5   — Significant deviation from design
1-3   — Design not implemented as specified
```

## 2. Accessibility Criteria (a11y-auditor)

| Check | Severity | WCAG Reference |
| --- | --- | --- |
| Keyboard navigation works for all interactive elements | BLOCKER | 2.1.1 |
| Focus visible on all focusable elements | BLOCKER | 2.4.7 |
| Form fields have accessible labels | BLOCKER | 1.3.1, 4.1.2 |
| Error messages connected via aria-describedby | HIGH | 1.3.1 |
| Color not the sole indicator | HIGH | 1.4.1 |
| Text contrast ratio ≥4.5:1 | HIGH | 1.4.3 |
| Dynamic content announced via aria-live | HIGH | 4.1.3 |
| Page has single h1, logical heading hierarchy | MEDIUM | 1.3.1, 2.4.6 |
| Images have alt text | MEDIUM | 1.1.1 |
| Skip link present on pages with navigation | MEDIUM | 2.4.1 |
| Focus trap in modals/dialogs | MEDIUM | 2.4.3 |
| axe-core reports zero violations | HIGH | N/A |

### Scoring (Accessibility)

```text
10/10 — Zero axe-core violations, full keyboard nav, all ARIA correct
8-9   — Zero axe-core violations, minor focus management gaps
6-7   — 1-2 axe violations, some missing ARIA attributes
4-5   — Multiple axe violations, keyboard nav incomplete
1-3   — Significant accessibility barriers
```

## 3. Performance Criteria (simulated-frontend-lead)

| Check | Severity | Threshold |
| --- | --- | --- |
| No unnecessary re-renders | HIGH | Components should memo where needed |
| Lazy loading for page components | HIGH | All pages use React.lazy + Suspense |
| Bundle size per route | MEDIUM | Initial JS < 200KB gzipped |
| No n+1 query patterns | HIGH | No loop of API calls |
| DuckDB queries use pagination | MEDIUM | LIMIT/OFFSET on listings |
| Images lazy-loaded | MEDIUM | loading="lazy" on below-fold images |
| Debounced search input | MEDIUM | 300ms debounce on DuckDB search |
| No inline object/array creation in JSX | HIGH | Causes unnecessary re-renders |
| memo/useMemo/useCallback used appropriately | MEDIUM | Not over-used, not missing where needed |

### Scoring (Performance)

```text
10/10 — Optimal: lazy loading, proper memoization, no unnecessary renders
8-9   — Minor optimization opportunities
6-7   — Some unnecessary re-renders or missing lazy loading
4-5   — Significant performance issues (n+1, no lazy loading)
1-3   — Major performance anti-patterns
```

## 4. Code Quality Criteria (frontend-code-reviewer)

| Check | Severity | Rule |
| --- | --- | --- |
| forwardRef + displayName on all components | HIGH | react-component-patterns |
| cn() for all class merging | HIGH | tailwind-cva-patterns |
| mdt- prefix on all Tailwind classes | BLOCKER | tailwind-cva-patterns |
| CVA for variant-based styling | HIGH | tailwind-cva-patterns |
| Library components used where available | HIGH | design-system |
| File size within limits (400 lines components, 200 pages) | MEDIUM | Rule 10 |
| Functions under 50 lines | MEDIUM | Coding style rules |
| No prop drilling beyond 2 levels | HIGH | Use context or composition |
| TypeScript strict — no `any`, no `as` type assertions | HIGH | — |
| Named exports (except lazy-loaded pages) | MEDIUM | — |
| Story traceability comment present | HIGH | `// [traces-to: US-XXX]` |

### Scoring (Code Quality)

```text
10/10 — All patterns followed, clean, readable, well-structured
8-9   — Minor deviations (1-2 missing displayName, etc.)
6-7   — Several pattern violations
4-5   — Significant pattern violations or messy code
1-3   — Doesn't follow project conventions
```

## 5. Security Criteria (frontend-code-reviewer)

| Check | Severity | Rule |
| --- | --- | --- |
| No dangerouslySetInnerHTML without DOMPurify | BLOCKER | XSS prevention |
| No tokens in localStorage/sessionStorage | BLOCKER | Auth token handling |
| No sensitive data in console.log | HIGH | Security patterns |
| No sensitive data in Redux or DuckDB | BLOCKER | Data layer rules |
| URL parameters validated with Zod | HIGH | Input validation |
| No eval() or equivalent | BLOCKER | Code execution |
| Forms have noValidate attribute | MEDIUM | Server-side backup validation |

### Scoring (Security)

```text
10/10 — Zero security issues found
8-9   — Minor issues (missing noValidate, etc.)
6-7   — One HIGH issue
4-5   — Multiple HIGH issues
1-3   — BLOCKER security issues present
```

## 6. i18n Compliance (frontend-code-reviewer)

| Check | Severity | Rule |
| --- | --- | --- |
| No hardcoded user-facing strings | BLOCKER | i18n patterns |
| Translation keys follow naming convention | HIGH | camelCase, namespaced |
| Dates formatted with Intl API | HIGH | Not string concatenation |
| Numbers formatted with Intl API | MEDIUM | Locale-aware formatting |
| Pluralization using count-based keys | MEDIUM | _one/_other suffixes |
| Hindi translations present for all keys | HIGH | Must be complete |
| No concatenated translated strings | HIGH | Full phrases as keys |

### Scoring (i18n)

```text
10/10 — Zero hardcoded strings, all translations present, Intl formatting
8-9   — Minor: 1-2 missing translations
6-7   — Some hardcoded strings or missing translations
4-5   — Significant i18n gaps
1-3   — i18n not implemented
```

## 7. Data Layer Discipline (frontend-code-reviewer)

| Check | Severity | Rule |
| --- | --- | --- |
| Listing pages use DuckDB pattern | BLOCKER | Data layer separation |
| Simple CRUD uses TanStack Query | HIGH | Not DuckDB for detail pages |
| UI state in Redux only | BLOCKER | No server data in Redux |
| Auth tokens in memory only | BLOCKER | Not Redux, not DuckDB |
| WebSocket events route through SyncManager | HIGH | Not directly to components |
| Query keys use factory pattern | MEDIUM | Consistent key structure |
| Tenant ID included in all DuckDB queries | BLOCKER | Multi-tenant isolation |

### Scoring (Data Layer)

```text
10/10 — Perfect separation, all patterns followed
8-9   — Minor deviation (e.g., missing query key factory)
6-7   — One layer misused
4-5   — Multiple layer violations
1-3   — Data layer architecture not followed
```

### Scoring (Story Completeness) — Rule #16

```text
10/10 — All stories in feature have frontend components, forms, and tests
8-9   — 1-2 stories missing minor UI elements (e.g., validation feedback)
6-7   — 1-2 stories entirely missing frontend implementation
4-5   — 50%+ stories missing frontend implementation
1-3   — Feature has frontend designs but almost no implementation
```

**How to check**: Read `docs/detailed-design/plan/story-design-map.json` for story list. Read `docs/detailed-design/frontend/per-story/` for expected components. Cross-reference against actual files in `src/frontend/src/features/`. Report MISSING stories as HIGH findings. This is the MOST IMPORTANT category — a beautiful page that covers 3 of 8 stories scores 3/10.

## Structured Findings JSON (MANDATORY)

Every review agent MUST produce a machine-parseable JSON file alongside the markdown report. This JSON is consumed by `frontend-lead` in the Resolution Loop (Wave 6) to route findings to fix agents and track progress across iterations.

### Output File
- Markdown report: `docs/frontend/reviews/<agent-name>-<story-id>.md` (human-readable, existing)
- **JSON findings: `docs/frontend/reviews/<agent-name>-<story-id>.findings.json`** (machine-parseable, NEW)

### JSON Schema
```json
{
  "agent": "<agent-name>",
  "run_id": "<uuid>",
  "iteration": 1,
  "verdict": "APPROVE|APPROVE_WITH_CONDITIONS|REQUEST_CHANGES|BLOCK",
  "score": 7.5,
  "findings": [
    {
      "id": "<PREFIX>-<NNN>",
      "severity": "blocker|high|medium|low",
      "category": "code-quality|security|i18n|data-layer|performance|accessibility|design-fidelity|import-validation|responsive|state-handling",
      "title": "<short title>",
      "file": "<relative file path from src/frontend/>",
      "line": null,
      "description": "<detailed description of the issue and what needs to change>",
      "fix_agent": "<agent-name that should fix this>",
      "wcag": "<WCAG criterion or null>"
    }
  ],
  "counts": {
    "blocker": 0,
    "high": 0,
    "medium": 0,
    "low": 0
  }
}
```

### Finding ID Prefixes
| Agent | Prefix |
|---|---|
| frontend-code-reviewer | `FCR` |
| a11y-auditor | `A11Y` |
| simulated-ux-reviewer | `UX` |
| simulated-frontend-lead | `FLR` |
| guardrail-report | `GR` |

### fix_agent Routing Guide

Every finding MUST include a `fix_agent` field. Use this routing table:

| Finding Category | Default fix_agent | Override When |
|---|---|---|
| Component patterns (forwardRef, displayName, CVA) | `component-generator` | If issue is in a page file → `page-generator` |
| Page implementation (missing pages, routing) | `page-generator` | — |
| Form implementation (validation, RHF) | `form-generator` | — |
| i18n (hardcoded strings, missing translations) | `i18n-generator` | If hardcoded string is inside a component → `component-generator` or `page-generator` (the agent that wrote the file) |
| State/DuckDB (skeleton stubs, Redux issues) | `state-architect` | — |
| Accessibility — component level (ARIA, keyboard) | `component-generator` | If issue is in a page/layout → `page-generator` |
| Accessibility — page level (skip nav, focus, headings) | `page-generator` | — |
| Build/config (tsconfig, vite, eslint) | `frontend-build-config` | — |
| Performance (debounce, memo, lazy loading) | `page-generator` | If issue is in a shared component → `component-generator` |
| Security (XSS, tokens, eval) | `page-generator` or `component-generator` | Route to whichever agent wrote the file with the vulnerability |
| WebSocket/SyncManager | `websocket-handler` | — |
| Design fidelity (spacing, colors, responsive) | `page-generator` | If issue is in a shared component → `component-generator` |
| Import validation (wrong library imports) | The agent that wrote the importing file | Check file ownership |
| API hooks (wrong patterns, missing params) | `api-hook-generator` | — |

**Rule**: If unsure, check which agent wrote the file (via `// [traces-to: ...]` or context summaries) and route to that agent.

### Recommendations = LOW Severity in JSON

Review agents often produce a `## Recommendations` section in their markdown report (e.g., "Add React Error Boundary", "Create useDebounce hook"). These MUST also be included in the `.findings.json` as findings with `"severity": "low"`. The Resolution Loop treats all severities equally — nothing escapes the loop, including recommendations.

If a recommendation is actionable (has a specific file to modify or component to create), include it as a finding with a `fix_agent`. If it's a general architectural suggestion with no specific file target, you may omit it from JSON but MUST note it in the markdown report under `### LOW`.

### Iteration Tracking

On re-review (iteration > 1), the review agent MUST:
1. Read the previous iteration's `.findings.json` to see what was flagged before
2. Check if previous findings are now fixed — mark them as resolved by NOT including them
3. Check for NEW issues introduced by fixes — include them with new IDs
4. Set `"iteration"` to the current iteration number
5. The `counts` must reflect the CURRENT state, not cumulative

## Common Mistakes

1. **Writing reviews without reading the component source** — Never score based on assumptions. Read every file being reviewed. Missing a `dangerouslySetInnerHTML` or a missing `tenant_id` in a DuckDB query because you skimmed is a review failure.

2. **Scoring without checking all 7 categories** — Every review must score all categories (design fidelity, accessibility, performance, code quality, security, i18n, data layer). Skipping a category can miss BLOCKER issues hiding in an unchecked area.

3. **Missing file:line references in findings** — Every finding must include the exact file path and line number so developers can locate the issue instantly. Vague findings like "some components have accessibility issues" are not actionable.

4. **Not applying verdict rules consistently** — The verdict is deterministic: any BLOCKER = BLOCK, 3+ HIGH = REQUEST_CHANGES, 1-2 HIGH = APPROVE_WITH_CONDITIONS. Don't override these rules based on subjective assessment.

5. **Skipping data layer discipline checks** — The data layer rules (DuckDB for listings, TanStack Query for CRUD, Redux for UI-only, tokens in memory) are the most commonly violated. Always verify that server data is NOT in Redux and tenant_id is in every DuckDB query.

6. **Not producing the findings JSON** — The JSON file is MANDATORY. Without it, the Resolution Loop cannot route findings to fix agents. If you only produce the markdown report, the loop breaks.
