# Frontend Development Phase — ARCHIVED

> **This phase has been merged into the Unified Detailed Design and Unified Implementation phases.**
>
> As of 2026-03-24, the frontend development pipeline is no longer a separate phase. Frontend agents now run alongside backend agents in a unified full-stack pipeline:
>
> - **Frontend design agents** (ui-architect, figma-analyzer, theme-generator, api-hook-generator, state-architect, i18n-generator, frontend-build-config, frontend-scaffolder) → merged into **Phase 2: Unified Detailed Design** (see [DETAILED-DESIGN-PHASE.md](DETAILED-DESIGN-PHASE.md))
>
> - **Frontend implementation agents** (component-generator, page-generator, form-generator, websocket-handler, frontend-test-spec-generator, frontend-code-reviewer, a11y-auditor) → merged into **Phase 3: Unified Implementation** (see [IMPLEMENTATION-PHASE.md](IMPLEMENTATION-PHASE.md))
>
> - **Frontend testing agents** (frontend-test-generator, a11y-auditor, frontend-code-reviewer) → merged into **Phase 4: Unified Cross-Cutting Testing** (see [TESTING-PHASE.md](TESTING-PHASE.md))
>
> - **Frontend review agents** (simulated-ux-reviewer, simulated-frontend-lead) → run in review waves of both Phase 3 (Implementation) and Phase 4 (Testing)
>
> ## Why This Was Merged
>
> 1. **Full-stack story TDD**: Each user story now drives both backend and frontend implementation in a single TDD cycle, ensuring tight integration
> 2. **Spec-driven design**: The detailed design phase now produces per-story specs covering both backend Go code and frontend React components
> 3. **Elimination of duplicate planning**: One story-spec-extractor, one test-planner, one feature-guardian — covering both stacks
> 4. **Better integration testing**: Feature-guardian validates cross-story coherence for both backend and frontend together
>
> ## Where to Find Frontend Documentation
>
> - Frontend tech stack constraints: [CLAUDE.md](../CLAUDE.md) (unchanged)
> - Frontend design wave model: [DETAILED-DESIGN-PHASE.md](DETAILED-DESIGN-PHASE.md) (Waves 1F, 2)
> - Frontend implementation wave model: [IMPLEMENTATION-PHASE.md](IMPLEMENTATION-PHASE.md) (Waves 1F, 2AF, 2B, 3-6)
> - Frontend testing wave model: [TESTING-PHASE.md](TESTING-PHASE.md) (Waves 2-6)
> - Frontend ownership matrices: in each unified phase document
> - Frontend skills: [SKILL-AGENT-MAP.md](../SKILL-AGENT-MAP.md)
> - Frontend directory structure: [IMPLEMENTATION-PHASE.md](IMPLEMENTATION-PHASE.md) directory reference
