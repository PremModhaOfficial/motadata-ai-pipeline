# Agent & Skill Execution Flow

This document visualizes the complete multi-agent fleet orchestration across all 6 phases of the software development lifecycle.

## Full Execution Flow

```mermaid
graph TD
    subgraph "Phase 1: Architecture Design"
        AL[architecture-lead<br/>Orchestrator] --> W1A[Wave 1]
        W1A --> SD[system-decomposer]

        AL --> W2A[Wave 2 — parallel]
        W2A --> API[api-designer]
        W2A --> IA[infrastructure-architect]
        W2A --> DA[database-architect]
        W2A --> PA[pattern-advisor]

        AL --> W3A[Wave 3 — parallel reviews]
        W3A --> sCTO[simulated-cto]
        W3A --> sSEC[simulated-security-architect]
        W3A --> sSRE[simulated-sre]
        W3A --> sTL[simulated-tech-lead]
        W3A --> sPO[simulated-product-owner]

        AL -->|synthesizes| ARCH_MD[ARCHITECTURE.md]
    end

    subgraph "Phase 2: Detailed Design"
        DDL[detailed-design-lead<br/>Orchestrator] --> W1D[Wave 1]
        W1D --> CD[component-designer]

        DDL --> W2D[Wave 2 — parallel]
        W2D --> ID[interface-designer]
        W2D --> DMD[data-model-designer]
        W2D --> SDKD[sdk-designer]
        W2D --> AD[algorithm-designer]
        W2D --> CON[concurrency-designer]

        DDL --> W3D[Wave 3 — parallel]
        W3D --> CGG[coding-guidelines-generator]
        W3D --> GV[guardrail-validator]

        DDL --> W4D[Wave 4 — parallel reviews]
        W4D --> sSD[simulated-senior-developer]
        W4D --> sQL[simulated-qa-lead]
        W4D --> sSE[simulated-security-engineer]
        W4D --> sDBA[simulated-dba]

        DDL -->|synthesizes| DD_MD[DETAILED-DESIGN.md]
    end

    subgraph "Phase 3: Implementation"
        IL[implementation-lead<br/>Orchestrator] --> W1I[Wave 1 — parallel]
        W1I --> SDKI[sdk-implementor]
        W1I --> MG[migration-generator]
        W1I --> BCG[build-config-generator]

        IL --> W2I[Wave 2 — per service]
        W2I --> CG[code-generator]
        CG --> TG[test-generator]

        IL --> W3I[Wave 3 — parallel]
        W3I --> CR[code-reviewer]
        W3I --> RA[refactoring-agent]
        W3I --> DOC[documentation-agent]

        IL --> W4I[Wave 4 — guardrails]
        W4I --> GR4[compile / lint / test<br/>coverage / security / secrets]

        IL --> W5I[Wave 5 — parallel reviews]
        W5I --> sSEng[simulated-senior-engineer]
        W5I --> sSecR[simulated-security-reviewer]
        W5I --> sQAE[simulated-qa-engineer]
        W5I --> sDevOps[simulated-devops-reviewer]

        IL --> W6I[Wave 6 — resolution]
        W6I -->|writes| IMPL_MD[IMPLEMENTATION-REPORT.md]
    end

    subgraph "Phase 4: Testing"
        TL[testing-lead<br/>Orchestrator] --> W1T[Wave 1]
        W1T --> TP[test-planner]

        TL --> W2T[Wave 2 — parallel]
        W2T --> TDA[test-data-agent]
        W2T --> CTA[contract-test-agent]

        TL --> W3T[Wave 3 — parallel]
        W3T --> UTA[unit-test-agent]
        W3T --> ITA[integration-test-agent]
        W3T --> ETA[e2e-test-agent]
        W3T --> PTA[performance-test-agent]
        W3T --> STA[security-test-agent]

        TL --> W4T[Wave 4 — parallel]
        W4T --> MTA[mutation-test-agent]
        W4T --> DEF[defect-analyzer]

        TL --> W5T[Wave 5 — guardrails]
        W5T --> GR5[unit / coverage / integration<br/>contract / perf / security<br/>fuzz / leak / flaky / tenant<br/>migration / mutation / trace]

        TL --> W6T[Wave 6 — parallel reviews]
        W6T --> sQAM[simulated-qa-manager]
        W6T --> sPE[simulated-performance-engineer]
        W6T --> sSecT[simulated-security-tester]
        W6T --> sUAT[simulated-uat-stakeholder]
        W6T --> sSDET[simulated-sdet-lead]

        TL --> W7T[Wave 7 — resolution]
        W7T -->|writes| TEST_MD[TESTING-REPORT.md]
    end

    subgraph "Phase 5: Frontend Development"
        FL[frontend-lead<br/>Orchestrator] --> W1F[Wave 1 — design analysis]
        W1F --> UIA[ui-architect]
        W1F --> FIG[figma-analyzer<br/>OPTIONAL]

        FL --> W2F[Wave 2 — foundation parallel]
        W2F --> THM[theme-generator]
        W2F --> AHG[api-hook-generator]
        W2F --> SAR[state-architect]
        W2F --> I18N[i18n-generator]
        W2F --> FBC[frontend-build-config]

        FL --> W3F[Wave 3 — implementation parallel]
        W3F --> CGEN[component-generator]
        W3F --> PGEN[page-generator]
        W3F --> FGEN[form-generator]
        W3F --> WSH[websocket-handler<br/>CONDITIONAL]

        FL --> W4F[Wave 4 — quality + guardrails]
        W4F --> FTG[frontend-test-generator]
        W4F --> FCR[frontend-code-reviewer]
        W4F --> A11Y[a11y-auditor]
        W4F --> FGR[frontend-guardrails<br/>tsc / eslint / vitest<br/>coverage / bundle / license / secrets]

        FL --> W5F[Wave 5 — reviews READ-ONLY]
        W5F --> sUXR[simulated-ux-reviewer]
        W5F --> sFLead[simulated-frontend-lead]

        FL --> W6F[Wave 6 — resolution]
        W6F -->|writes| FE_MD[FRONTEND-REPORT.md]
    end

    subgraph "Phase 6: Feedback & Self-Learning"
        FB_W1[Wave 1 — telemetry]
        FB_W1 --> MC[metrics-collector]

        FB_W2[Wave 2 — retrospective]
        FB_W2 --> PR[phase-retrospector]

        FB_W3[Wave 3 — cross-phase analysis]
        FB_W3 --> RCT[root-cause-tracer]
        FB_W3 --> IMP[improvement-planner]

        FB_W4[Wave 4 — learning]
        FB_W4 --> LE[learning-engine]
        FB_W4 --> BM[baseline-manager]

        FB_W4 -->|writes| EVO_MD[evolution-report.md]
    end

    %% Phase connections — parallel backend + frontend after Architecture
    ARCH_MD --> DDL
    ARCH_MD --> FL
    DD_MD --> IL
    IMPL_MD --> TL

    %% Both pipelines feed into Feedback
    TEST_MD --> FB_W1
    FE_MD --> FB_W1

    style AL fill:#ff6b6b,color:#fff
    style DDL fill:#ff6b6b,color:#fff
    style IL fill:#ff6b6b,color:#fff
    style TL fill:#ff6b6b,color:#fff
    style FL fill:#ff6b6b,color:#fff
    style ARCH_MD fill:#51cf66,color:#fff
    style DD_MD fill:#51cf66,color:#fff
    style IMPL_MD fill:#51cf66,color:#fff
    style TEST_MD fill:#51cf66,color:#fff
    style FE_MD fill:#51cf66,color:#fff
    style EVO_MD fill:#51cf66,color:#fff
```

## Skill Mapping per Phase

```mermaid
graph LR
    subgraph "Cross-Phase Skills (ALL agents)"
        SK1[/decision-logging/]
        SK2[/context-summary-writing/]
        SK3[/lifecycle-events/]
        SK4[/conflict-resolution/]
        SK5[/multi-tenancy-patterns/]
    end

    subgraph "Architecture Skills"
        SKA1[/ddd-decomposition/]
        SKA2[/openapi-spec-design/]
        SKA3[/asyncapi-nats-design/]
        SKA4[/aws-infrastructure-design/]
        SKA5[/postgresql-schema-design/]
        SKA6[/security-threat-modeling/]
    end

    subgraph "Detailed Design Skills"
        SKD1[/go-hexagonal-architecture/]
        SKD2[/go-struct-interface-design/]
        SKD3[/go-error-handling-patterns/]
        SKD4[/go-concurrency-patterns/]
        SKD5[/postgresql-rls-migration/]
        SKD6[/sdk-library-design/]
        SKD7[/workflow-state-machine-design/]
        SKD8[/dto-validation-design/]
    end

    subgraph "Implementation Skills"
        SKI1[/go-service-scaffold/]
        SKI2[/nats-patterns/]
        SKI3[/testing-patterns/]
        SKI4[/error-handling/]
        SKI5[/postgres-patterns/]
        SKI6[/auth-middleware/]
    end

    subgraph "Testing Skills"
        SKT1[/table-driven-tests/]
        SKT2[/testcontainers-setup/]
        SKT3[/mock-patterns/]
        SKT4[/k6-load-tests/]
        SKT5[/pact-contracts/]
        SKT6[/e2e-patterns/]
        SKT7[/fuzz-patterns/]
    end

    subgraph "Frontend Skills"
        SKF1[/design-system/]
        SKF2[/react-component-patterns/]
        SKF3[/tailwind-cva-patterns/]
        SKF4[/tanstack-query-patterns/]
        SKF5[/react-hook-form-zod/]
        SKF6[/redux-toolkit-patterns/]
        SKF7[/react-router-patterns/]
        SKF8[/duckdb-patterns/]
        SKF9[/websocket-patterns/]
        SKF10[/vitest-rtl-patterns/]
        SKF11[/playwright-e2e-patterns/]
        SKF12[/frontend-a11y-patterns/]
        SKF13[/frontend-security-patterns/]
        SKF14[/frontend-review-criteria/]
        SKF15[/figma-to-code/]
        SKF16[/i18n-patterns/]
    end

    subgraph "Feedback Skills"
        SKFB1[/feedback-analysis/]
    end
```

## Agent-to-Skill Usage Matrix

```mermaid
graph TD
    subgraph "Architecture Agents → Skills"
        SD2[system-decomposer] -.-> A1[/ddd-decomposition/]
        API2[api-designer] -.-> A2[/openapi-spec-design/]
        API2 -.-> A3[/asyncapi-nats-design/]
        IA2[infrastructure-architect] -.-> A4[/aws-infrastructure-design/]
        DA2[database-architect] -.-> A5[/postgresql-schema-design/]
        sSEC2[simulated-security-architect] -.-> A6[/security-threat-modeling/]
    end

    subgraph "Design Agents → Skills"
        CD2[component-designer] -.-> D1[/go-hexagonal-architecture/]
        CD2 -.-> D2[/go-struct-interface-design/]
        SDKD2[sdk-designer] -.-> D3[/go-error-handling-patterns/]
        CON2[concurrency-designer] -.-> D4[/go-concurrency-patterns/]
        DMD2[data-model-designer] -.-> D5[/postgresql-rls-migration/]
        SDKD2 -.-> D6[/sdk-library-design/]
        AD2[algorithm-designer] -.-> D7[/workflow-state-machine-design/]
        ID2[interface-designer] -.-> D8[/dto-validation-design/]
    end

    subgraph "Implementation Agents → Skills"
        CG2[code-generator] -.-> I1[/go-service-scaffold/]
        SDKI2[sdk-implementor] -.-> I2[/nats-patterns/]
        TG2[test-generator] -.-> I3[/testing-patterns/]
        SDKI2 -.-> I4[/error-handling/]
        CG2 -.-> I5[/postgres-patterns/]
        SDKI2 -.-> I6[/auth-middleware/]
    end

    subgraph "Testing Agents → Skills"
        UTA2[unit-test-agent] -.-> T1[/table-driven-tests/]
        ITA2[integration-test-agent] -.-> T2[/testcontainers-setup/]
        UTA2 -.-> T3[/mock-patterns/]
        PTA2[performance-test-agent] -.-> T4[/k6-load-tests/]
        CTA2[contract-test-agent] -.-> T5[/pact-contracts/]
        ETA2[e2e-test-agent] -.-> T6[/e2e-patterns/]
        STA2[security-test-agent] -.-> T7[/fuzz-patterns/]
    end

    subgraph "Frontend Agents → Skills"
        UIA2[ui-architect] -.-> F1[/design-system/]
        UIA2 -.-> F7[/react-router-patterns/]
        FIG2[figma-analyzer] -.-> F15[/figma-to-code/]
        THM2[theme-generator] -.-> F3[/tailwind-cva-patterns/]
        AHG2[api-hook-generator] -.-> F4[/tanstack-query-patterns/]
        SAR2[state-architect] -.-> F6[/redux-toolkit-patterns/]
        SAR2 -.-> F8[/duckdb-patterns/]
        SAR2 -.-> F9[/websocket-patterns/]
        I18N2[i18n-generator] -.-> F16[/i18n-patterns/]
        FBC2[frontend-build-config] -.-> F3b[/tailwind-cva-patterns/]
        CGEN2[component-generator] -.-> F2[/react-component-patterns/]
        CGEN2 -.-> F3c[/tailwind-cva-patterns/]
        PGEN2[page-generator] -.-> F2b[/react-component-patterns/]
        PGEN2 -.-> F8b[/duckdb-patterns/]
        FGEN2[form-generator] -.-> F5[/react-hook-form-zod/]
        WSH2[websocket-handler] -.-> F9b[/websocket-patterns/]
        FTG2[frontend-test-generator] -.-> F10[/vitest-rtl-patterns/]
        FTG2 -.-> F11[/playwright-e2e-patterns/]
        FCR2[frontend-code-reviewer] -.-> F12[/frontend-a11y-patterns/]
        FCR2 -.-> F13[/frontend-security-patterns/]
        A11Y2[a11y-auditor] -.-> F12b[/frontend-a11y-patterns/]
        sUXR2[simulated-ux-reviewer] -.-> F14[/frontend-review-criteria/]
        sFLead2[simulated-frontend-lead] -.-> F14b[/frontend-review-criteria/]
    end

    subgraph "Feedback Agents → Skills"
        MC2[metrics-collector] -.-> FB1[/feedback-analysis/]
        RCT2[root-cause-tracer] -.-> FB1b[/feedback-analysis/]
        LE2[learning-engine] -.-> FB1c[/feedback-analysis/]
    end
```

## Phase Summary

| Phase | Orchestrator | Waves | Agents | Skills | Output |
|-------|-------------|-------|--------|--------|--------|
| Architecture Design | `architecture-lead` | 3 | 10 | 6 phase + 5 cross-phase | `ARCHITECTURE.md` |
| Detailed Design | `detailed-design-lead` | 4 | 10 | 8 phase + 5 cross-phase | `DETAILED-DESIGN.md` |
| Implementation | `implementation-lead` | 6 | 10 | 6 phase + 5 cross-phase | `IMPLEMENTATION-REPORT.md` |
| Testing | `testing-lead` | 7 | 12 | 7 phase + 5 cross-phase | `TESTING-REPORT.md` |
| Frontend Development | `frontend-lead` | 6 | 17 | 16 phase + 5 cross-phase | `FRONTEND-REPORT.md` |
| Feedback & Self-Learning | _(no lead)_ | 4 | 6 | 1 phase + 5 cross-phase | `evolution-report.md` |
| **Total** | **5** | **30** | **~65** | **~49** | **6 synthesis docs** |

## Legend

| Symbol | Meaning |
|--------|---------|
| Red nodes | Phase orchestrators (leads) |
| Green nodes | Final synthesis documents |
| Solid arrows (`-->`) | Execution flow (sequential/parallel) |
| Dashed arrows (`-.->`) | Skill invocation by agent |
| `simulated-*` | Read-only review agents (never modify artifacts) |

## Execution Rules

1. **Phase 1 is the gateway** — Architecture must complete before any other phase starts
2. **Backend and Frontend run in parallel** — After Architecture completes, Phases 2-4 (backend) and Phase 5 (frontend) execute independently
3. **Backend phases are sequential** — Phase 2 → 3 → 4 (each output feeds the next)
4. **Phase 6 waits for both pipelines** — Feedback runs only after BOTH Testing and Frontend complete
5. **Waves within a phase are sequential** — Wave N must complete before Wave N+1 starts
6. **Agents within a wave run in parallel** — unless explicitly marked sequential
7. **Skills are passive knowledge** — they inform decisions but don't produce output files
8. **Cross-phase skills** are available to ALL agents in every phase
9. **Review agents are read-only** — they write only to their phase's `reviews/` directory
10. **Cross-pipeline contract** — OpenAPI specs from Architecture are the contract between backend and frontend
