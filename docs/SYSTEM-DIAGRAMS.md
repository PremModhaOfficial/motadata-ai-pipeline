# Multi-Agent Fleet — System Visualization

> **Architecture Constraint**: Fully event-driven. ALL inter-service communication via NATS JetStream (pub/sub, request-reply, KV, object store). NO HTTP/gRPC between services. HTTP exists ONLY at the API Gateway for external clients.

## 0. Event-Driven Service Communication Model

```mermaid
flowchart TB
    EXT["External Clients<br/>(Browser, Mobile, CLI)"]

    subgraph GW["API Gateway — HTTP Ingress"]
        HTTP["HTTP/REST<br/>OpenAPI 3.1"]
    end

    subgraph NATS["NATS JetStream — Sole Inter-Service Transport"]
        PUB["Pub/Sub<br/>Domain Events"]
        RR["Request-Reply<br/>Synchronous Queries"]
        KV["KV Store<br/>Shared State"]
        OBJ["Object Store<br/>Binary Payloads"]
    end

    subgraph Services["Microservices — Event-Driven"]
        S1["Identity Service"]
        S2["Access Control Service"]
        S3["Org Structure Service"]
        S4["Notification Service"]
        S5["Account Service"]
    end

    EXT -->|"HTTP only"| HTTP
    HTTP -->|"NATS request-reply"| RR
    RR <-->|"subscribe + reply"| S1 & S2 & S3 & S4 & S5
    S1 & S2 & S3 & S4 & S5 -->|"publish domain events"| PUB
    PUB -->|"subscribe"| S1 & S2 & S3 & S4 & S5
    S1 & S2 & S3 -->|"read/write"| KV
    S4 -->|"store attachments"| OBJ

    style GW fill:#e3f2fd,stroke:#1565c0
    style NATS fill:#e8f5e9,stroke:#2e7d32
    style Services fill:#fff3e0,stroke:#e65100

    linkStyle 0 stroke:#1565c0,stroke-width:3
    linkStyle 1 stroke:#2e7d32,stroke-width:3
```

---

## 1. System Overview — End-to-End Pipeline (76 Agents, 6 Phases)

```mermaid
flowchart TB
    subgraph P1["Phase 1: Architecture Design"]
        direction TB
        AL[architecture-lead<br/>opus]
        W1A[Wave 1<br/>1 agent]
        W2A[Wave 2<br/>4 agents]
        W3A[Wave 3<br/>5 reviewers]
        AL --> W1A --> W2A --> W3A
    end

    subgraph BACKEND["Backend Track"]
        direction TB
        subgraph P2["Phase 2: Detailed Design"]
            direction TB
            DDL[detailed-design-lead<br/>opus]
            W1D[Wave 1<br/>3 agents]
            W2D[Wave 2<br/>3 agents]
            W3D[Wave 3<br/>1 agent]
            W4D[Wave 4<br/>5 reviewers]
            DDL --> W1D --> W2D --> W3D --> W4D
        end

        subgraph P3["Phase 3: Implementation"]
            direction TB
            IL[implementation-lead<br/>opus]
            W1I[Wave 1<br/>3 agents]
            W2I[Wave 2<br/>per-service]
            W3I[Wave 3<br/>3 agents]
            W4I[Wave 4<br/>guardrails]
            W5I[Wave 5<br/>4 reviewers]
            W6I[Wave 6<br/>resolution]
            IL --> W1I --> W2I --> W3I --> W4I --> W5I --> W6I
        end

        subgraph P4["Phase 4: Testing"]
            direction TB
            TL[testing-lead<br/>opus]
            W1T[Wave 1<br/>1 agent]
            W2T[Wave 2<br/>2 agents]
            W3T[Wave 3<br/>5 agents]
            W4T[Wave 4<br/>2 agents]
            W5T[Wave 5<br/>guardrails]
            W6T[Wave 6<br/>5 reviewers]
            W7T[Wave 7<br/>resolution]
            TL --> W1T --> W2T --> W3T --> W4T --> W5T --> W6T --> W7T
        end

        P2 -->|DETAILED-DESIGN.md| P3
        P3 -->|src/ + REPORT.md| P4
    end

    subgraph FRONTEND["Frontend Track"]
        subgraph P5["Phase 5: Frontend Development"]
            direction TB
            FL[frontend-lead<br/>opus]
            W1F[Wave 1<br/>1-2 agents]
            W2F[Wave 2<br/>5 agents]
            W3F[Wave 3<br/>3-4 agents]
            W4F[Wave 4<br/>4 agents + guardrails]
            W5F[Wave 5<br/>2 reviewers]
            W6F[Wave 6<br/>resolution]
            FL --> W1F --> W2F --> W3F --> W4F --> W5F --> W6F
        end
    end

    subgraph P6["Phase 6: Feedback & Self-Learning"]
        direction TB
        LE[learning-engine<br/>opus]
        W1FB[Wave 1<br/>telemetry]
        W2FB[Wave 2<br/>retrospective]
        W3FB[Wave 3<br/>analysis]
        W4FB[Wave 4<br/>evolution]
        LE --- W1FB --> W2FB --> W3FB --> W4FB
    end

    P1 -->|"ARCHITECTURE.md<br/>OpenAPI specs"| BACKEND
    P1 -->|"ARCHITECTURE.md<br/>OpenAPI specs<br/>entity models"| FRONTEND

    BACKEND --> P6
    FRONTEND --> P6
    P6 -.->|"prompt patches<br/>new skills<br/>baselines"| P1

    style P1 fill:#e8f5e9
    style BACKEND fill:#e3f2fd,stroke:#1565c0,stroke-dasharray:5
    style FRONTEND fill:#f3e5f5,stroke:#7b1fa2,stroke-dasharray:5
    style P6 fill:#fce4ec
```

---

## 2. Architecture Phase — Wave Detail (11 agents)

```mermaid
flowchart TB
    REQ[(docs/requirements/)]

    subgraph Wave1["Wave 1 — Sequential"]
        SD[system-decomposer<br/>opus]
    end

    subgraph Wave2["Wave 2 — Parallel"]
        DB[database-architect<br/>sonnet]
        API[api-designer<br/>sonnet]
        INFRA[infrastructure-architect<br/>sonnet]
        PAT[pattern-advisor<br/>sonnet]
    end

    subgraph Wave3["Wave 3 — Review Only"]
        CTO[simulated-cto<br/>opus]
        SEC[simulated-security-architect<br/>opus]
        SRE[simulated-sre<br/>opus]
        TL[simulated-tech-lead<br/>opus]
        PO[simulated-product-owner<br/>opus]
    end

    AL((architecture-lead<br/>opus))

    REQ --> AL
    AL --> SD
    SD -->|service-map.md<br/>bounded-contexts.md| Wave2
    DB -->|data-summary.md| API
    API & DB & INFRA & PAT -->|context summaries| Wave3
    Wave3 -->|reviews| AL
    AL -->|ARCHITECTURE.md| OUT[(docs/architecture/)]

    style AL fill:#ff6b6b,color:#fff
    style Wave1 fill:#e8f5e9
    style Wave2 fill:#e3f2fd
    style Wave3 fill:#fff3e0
```

---

## 3. Detailed Design Phase — Wave Detail (13 agents)

```mermaid
flowchart TB
    ARCH[(docs/architecture/)]

    subgraph Wave1["Wave 1 — Parallel Foundations"]
        CD[component-designer<br/>opus]
        DMD[data-model-designer<br/>opus]
        SDKD[sdk-designer<br/>opus]
    end

    subgraph Wave2["Wave 2 — Parallel, depends on W1"]
        ID[interface-designer<br/>sonnet]
        AD[algorithm-designer<br/>opus]
        CON[concurrency-designer<br/>sonnet]
    end

    subgraph Wave3["Wave 3 — Sequential"]
        CGG[coding-guidelines-generator<br/>sonnet]
    end

    subgraph Wave4["Wave 4 — Validation"]
        GV[guardrail-validator<br/>sonnet]
        SSD[simulated-senior-developer<br/>opus]
        SDBA[simulated-dba<br/>opus]
        SQL[simulated-qa-lead<br/>opus]
        SSE[simulated-security-engineer<br/>opus]
    end

    DDL((detailed-design-lead<br/>opus))

    ARCH --> DDL
    DDL --> Wave1
    CD & DMD & SDKD -->|context summaries| Wave2
    ID & AD & CON -->|context summaries| Wave3
    CGG --> Wave4
    Wave4 -->|reviews + guardrails| DDL
    DDL -->|DETAILED-DESIGN.md| OUT[(docs/detailed-design/)]

    style DDL fill:#ff6b6b,color:#fff
    style Wave1 fill:#e8f5e9
    style Wave2 fill:#e3f2fd
    style Wave3 fill:#f3e5f5
    style Wave4 fill:#fff3e0
```

---

## 4. Implementation Phase — Wave Detail (13 agents)

```mermaid
flowchart TB
    DD[(docs/detailed-design/)]

    subgraph Wave1["Wave 1 — Parallel Foundations"]
        SDK[sdk-implementor<br/>sonnet]
        MIG[migration-generator<br/>sonnet]
        BCG[build-config-generator<br/>sonnet]
    end

    subgraph Wave2["Wave 2 — Per Service"]
        CG[code-generator<br/>sonnet]
        TG[test-generator<br/>sonnet]
        CG -->|per service| TG
    end

    subgraph Wave3["Wave 3 — Quality"]
        CR[code-reviewer<br/>sonnet]
        RA[refactoring-agent<br/>sonnet]
        DOC[documentation-agent<br/>sonnet]
        CR -->|findings| RA
    end

    subgraph Wave4["Wave 4 — Automated Guardrails"]
        GR[9 guardrail scripts]
    end

    subgraph Wave5["Wave 5 — Human Reviews"]
        SSEng[simulated-senior-engineer<br/>opus]
        SSR[simulated-security-reviewer<br/>opus]
        SQE[simulated-qa-engineer<br/>opus]
        SDR[simulated-devops-reviewer<br/>opus]
    end

    IL((implementation-lead<br/>opus))

    DD --> IL
    IL --> Wave1
    SDK -->|src/pkg/| Wave2
    Wave2 -->|src/services/| Wave3
    Wave3 --> Wave4
    Wave4 --> Wave5
    Wave5 -->|reviews| IL
    IL -->|IMPLEMENTATION-REPORT.md| OUT[(src/ + docs/implementation/)]

    style IL fill:#ff6b6b,color:#fff
    style Wave1 fill:#e8f5e9
    style Wave2 fill:#e3f2fd
    style Wave3 fill:#f3e5f5
    style Wave4 fill:#fce4ec
    style Wave5 fill:#fff3e0
```

---

## 5. Testing Phase — Wave Detail (16 agents)

```mermaid
flowchart TB
    SRC[(src/ + docs/)]

    subgraph Wave1["Wave 1 — Planning"]
        TP[test-planner<br/>sonnet]
    end

    subgraph Wave2["Wave 2 — Test Infrastructure"]
        TDA[test-data-agent<br/>sonnet]
        CTA[contract-test-agent<br/>sonnet]
    end

    subgraph Wave3["Wave 3 — Test Generation"]
        UTA[unit-test-agent<br/>sonnet]
        ITA[integration-test-agent<br/>sonnet]
        E2E[e2e-test-agent<br/>opus]
        PTA[performance-test-agent<br/>opus]
        STA[security-test-agent<br/>opus]
    end

    subgraph Wave4["Wave 4 — Advanced Analysis"]
        MUT[mutation-test-agent<br/>opus]
        DEF[defect-analyzer<br/>sonnet]
    end

    subgraph Wave5["Wave 5 — Guardrails"]
        TGR[14 guardrail scripts]
    end

    subgraph Wave6["Wave 6 — Human Reviews"]
        QAM[simulated-qa-manager<br/>opus]
        SPE[simulated-performance-engineer<br/>opus]
        SST[simulated-security-tester<br/>opus]
        UAT[simulated-uat-stakeholder<br/>opus]
        SDET[simulated-sdet-lead<br/>opus]
    end

    TLead((testing-lead<br/>opus))

    SRC --> TLead
    TLead --> TP
    TP -->|test plan| Wave2
    TDA & CTA -->|fixtures + contracts| Wave3
    Wave3 -->|test results| Wave4
    Wave4 --> Wave5
    Wave5 --> Wave6
    Wave6 -->|reviews| TLead
    TLead -->|TESTING-REPORT.md| OUT[(docs/testing/)]

    style TLead fill:#ff6b6b,color:#fff
    style Wave1 fill:#e8f5e9
    style Wave2 fill:#e3f2fd
    style Wave3 fill:#f3e5f5
    style Wave4 fill:#fff9c4
    style Wave5 fill:#fce4ec
    style Wave6 fill:#fff3e0
```

---

## 6. Frontend Development Phase — Wave Detail (17 agents)

```mermaid
flowchart TB
    ARCH[(docs/architecture/<br/>OpenAPI specs +<br/>entity models)]
    FIGMA["Figma URL<br/>(optional)"]
    LIB["lib/motadata-react-library/<br/>(local, READ-ONLY)"]

    subgraph Wave1["Wave 1 — Design Analysis"]
        UIA[ui-architect<br/>sonnet]
        FIG[figma-analyzer<br/>sonnet<br/>OPTIONAL]
    end

    subgraph Wave2["Wave 2 — Foundation (Parallel)"]
        THM[theme-generator<br/>sonnet]
        AHG[api-hook-generator<br/>sonnet]
        SA[state-architect<br/>sonnet]
        I18N[i18n-generator<br/>sonnet]
        FBC[frontend-build-config<br/>sonnet]
    end

    subgraph Wave3["Wave 3 — Implementation (Parallel)"]
        COMP[component-generator<br/>sonnet]
        PG[page-generator<br/>sonnet]
        FRM[form-generator<br/>sonnet]
        WS[websocket-handler<br/>sonnet<br/>CONDITIONAL]
    end

    subgraph Wave4["Wave 4 — Quality + Guardrails (Parallel)"]
        FTG[frontend-test-generator<br/>sonnet]
        FCR[frontend-code-reviewer<br/>sonnet]
        A11Y[a11y-auditor<br/>sonnet]
        FGRD[10 guardrail scripts]
    end

    subgraph Wave5["Wave 5 — Reviews (READ-ONLY)"]
        UXR[simulated-ux-reviewer<br/>opus]
        SFL[simulated-frontend-lead<br/>opus]
    end

    FLead((frontend-lead<br/>opus))

    ARCH --> FLead
    FIGMA -.->|"if provided"| FIG
    LIB -.->|"component catalog"| COMP & UIA & THM
    FLead --> Wave1
    UIA -->|component tree<br/>routing map| Wave2
    FIG -.->|design spec| Wave2
    Wave2 -->|types + hooks + slices +<br/>i18n + build config| Wave3
    Wave3 -->|pages + components +<br/>forms| Wave4
    Wave4 -->|tests + reviews +<br/>guardrail results| Wave5
    Wave5 -->|reviews| FLead
    FLead -->|FRONTEND-REPORT.md| OUT[(src/frontend/ + e2e/ +<br/>docs/frontend/)]

    style FLead fill:#ff6b6b,color:#fff
    style Wave1 fill:#e8f5e9
    style Wave2 fill:#e3f2fd
    style Wave3 fill:#f3e5f5
    style Wave4 fill:#fce4ec
    style Wave5 fill:#fff3e0
    style LIB fill:#c8e6c9,stroke:#2e7d32
```

---

## 7. Feedback & Self-Learning Loop (6 agents)

```mermaid
flowchart TB
    subgraph Inputs["All Phase Outputs"]
        A1[ARCHITECTURE.md]
        A2[DETAILED-DESIGN.md]
        A3[IMPLEMENTATION-REPORT.md]
        A4[TESTING-REPORT.md]
        A5[FRONTEND-REPORT.md]
        DL[decision-log.jsonl<br/>x5 phases]
        DEF[defect-log.jsonl]
        RV[review findings<br/>x5 phases]
    end

    subgraph W1["Wave 1: Telemetry"]
        MC[metrics-collector<br/>sonnet]
    end

    subgraph W2["Wave 2: Retrospective"]
        PR[phase-retrospector<br/>sonnet]
    end

    subgraph W3["Wave 3: Cross-Phase Analysis"]
        RCT[root-cause-tracer<br/>sonnet]
        IP[improvement-planner<br/>sonnet]
    end

    subgraph W4["Wave 4: Learning & Evolution"]
        LE[learning-engine<br/>opus]
        BM[baseline-manager<br/>sonnet]
    end

    subgraph Outputs["Self-Learning Outputs"]
        TEL[agent-telemetry.jsonl<br/>quality scores]
        RETRO[phase-retro.md<br/>patterns]
        BP[backpatch-log.jsonl<br/>root causes]
        IMP[improvement-plan.md<br/>action items]
        PP[prompt patches<br/>max 10/run]
        NS[new skills<br/>max 3/run]
        NG[new guardrails<br/>max 2/run]
        BL[baselines<br/>quality/coverage/perf]
    end

    Inputs --> MC
    MC -->|quality scores| TEL
    MC --> PR
    PR -->|patterns| RETRO
    PR --> RCT & IP
    RCT -->|defect traces| BP
    IP -->|improvements| IMP
    RCT & IP --> LE & BM
    LE -->|safe auto-apply| PP & NS & NG
    BM -->|regression detection| BL

    PP -.->|append to<br/>.claude/agents/*.md| NEXT[Next Pipeline Run]
    NS -.->|create in<br/>.claude/skills/| NEXT
    NG -.->|create in<br/>scripts/guardrails/| NEXT
    BL -.->|compare against| NEXT

    style LE fill:#ff6b6b,color:#fff
    style W1 fill:#e8f5e9
    style W2 fill:#e3f2fd
    style W3 fill:#f3e5f5
    style W4 fill:#fff9c4
    style Outputs fill:#e0f7fa
```

---

## 8. Inter-Phase Data Flow

```mermaid
flowchart TB
    subgraph Phase1["Phase 1: Architecture"]
        ARCH_OUT["ARCHITECTURE.md<br/>service-map.md<br/>api/ OpenAPI specs<br/>data/ schemas<br/>infrastructure/<br/>patterns/"]
    end

    subgraph BACKEND_TRACK["Backend Track (Sequential)"]
        subgraph Phase2["Phase 2: Detailed Design"]
            DD_IN["Read: architecture/*"]
            DD_OUT["DETAILED-DESIGN.md<br/>components/<br/>interfaces/<br/>data-models/<br/>algorithms/<br/>concurrency/<br/>sdk/<br/>coding-guidelines/"]
            DD_IN --> DD_OUT
        end

        subgraph Phase3["Phase 3: Implementation"]
            IM_IN["Read: detailed-design/*"]
            IM_OUT["src/pkg/<br/>src/services/<br/>migrations/<br/>Dockerfiles<br/>CI config<br/>IMPLEMENTATION-REPORT.md"]
            IM_IN --> IM_OUT
        end

        subgraph Phase4["Phase 4: Testing"]
            TE_IN["Read: src/* +<br/>detailed-design/* +<br/>requirements/*"]
            TE_OUT["test suites<br/>coverage reports<br/>defect-log.jsonl<br/>TESTING-REPORT.md"]
            TE_IN --> TE_OUT
        end

        DD_OUT -->|mandatory| IM_IN
        IM_OUT -->|mandatory| TE_IN
    end

    subgraph FRONTEND_TRACK["Frontend Track (Parallel)"]
        subgraph Phase5["Phase 5: Frontend"]
            FE_IN["Read: architecture/api/<br/>OpenAPI specs +<br/>entity models +<br/>lib/motadata-react-library/"]
            FE_OUT["src/frontend/<br/>e2e/<br/>FRONTEND-REPORT.md"]
            FE_IN --> FE_OUT
        end
    end

    subgraph Phase6["Phase 6: Feedback"]
        FB_IN["Read: ALL phase<br/>reports + logs"]
        FB_OUT["telemetry<br/>baselines<br/>prompt patches<br/>new skills"]
        FB_IN --> FB_OUT
    end

    ARCH_OUT -->|mandatory| DD_IN
    ARCH_OUT -->|"OpenAPI specs<br/>entity models"| FE_IN
    TE_OUT --> FB_IN
    FE_OUT --> FB_IN
    FB_OUT -.->|"evolution<br/>next run"| Phase1

    style Phase1 fill:#e8f5e9
    style BACKEND_TRACK fill:#e3f2fd,stroke:#1565c0,stroke-dasharray:5
    style FRONTEND_TRACK fill:#f3e5f5,stroke:#7b1fa2,stroke-dasharray:5
    style Phase6 fill:#fce4ec
```

---

## 9. Cross-Pipeline Contract Flow

```mermaid
flowchart LR
    subgraph ARCH["Architecture Phase"]
        OAPI["OpenAPI specs<br/>docs/architecture/api/<br/>openapi-specs/"]
        EM["Entity models<br/>entity-relationship.md"]
    end

    subgraph BE["Backend: Implementation"]
        CG["code-generator"]
        CG -->|"if API changes"| UPDATE["Update OpenAPI spec<br/>+ flag frontend-lead"]
    end

    subgraph FE["Frontend: Wave 2"]
        AHG["api-hook-generator<br/>reads OpenAPI specs"]
        AHG --> TS["TypeScript types<br/>+ TanStack Query hooks"]
    end

    subgraph GUARD["Frontend Guardrail"]
        ACC["api-contract-check.sh<br/>validates TS types<br/>vs OpenAPI specs"]
    end

    OAPI -->|"contract"| AHG
    OAPI -->|"contract"| CG
    EM -->|"entity models"| AHG
    TS --> ACC
    UPDATE -.->|"re-generate"| AHG

    style OAPI fill:#ff6b6b,color:#fff
    style ACC fill:#fce4ec
```

---

## 10. Automated Hook & Trigger Chain

```mermaid
flowchart TB
    subgraph PostToolUse["PostToolUse Hooks — On Every Write/Edit"]
        H1["detailed-design/*.go<br/>→ naming-conventions.sh"]
        H2["src/*.go<br/>→ goimports + gofumpt"]
        H3["src/*_test.go<br/>→ go vet"]
        H4["src/frontend/*.ts|tsx<br/>→ prettier"]
    end

    subgraph SubagentStop["SubagentStop Hooks — On Agent Completion"]
        S1["guardrail-validator completes<br/>→ guardrail-runner.sh"]
        S2["code-generator completes<br/>→ compile-check.sh"]
        S3["test-generator completes<br/>→ test-check.sh"]
        S4["unit-test-agent completes<br/>→ unit-test-gate.sh"]
        S5["integration-test-agent completes<br/>→ integration-test-gate.sh"]
        S6["contract-test-agent completes<br/>→ contract-test-gate.sh"]
        S7["testing-lead completes<br/>→ evolution-runner.sh"]
        S8["frontend-lead completes<br/>→ evolution-runner.sh"]
        S9["frontend-code-reviewer completes<br/>→ frontend guardrail-runner.sh"]
    end

    S7 -->|"AUTO-TRIGGERS<br/>FEEDBACK PIPELINE"| FB[Feedback Phase<br/>Wave 1-4]
    S8 -->|"AUTO-TRIGGERS<br/>FEEDBACK PIPELINE"| FB
    FB -->|"prompt patches<br/>new skills<br/>new guardrails"| NEXT["Next Pipeline Run"]

    style S7 fill:#ff6b6b,color:#fff
    style S8 fill:#ff6b6b,color:#fff
    style FB fill:#fce4ec
    style NEXT fill:#e8f5e9
```

---

## 11. Agent Taxonomy — 76 Agents by Role

```mermaid
mindmap
  root((76 Agents))
    Architecture Phase — 11
      Lead
        architecture-lead opus
      Design Agents
        system-decomposer opus
        api-designer sonnet
        database-architect sonnet
        infrastructure-architect sonnet
        pattern-advisor sonnet
      Reviewers
        simulated-cto opus
        simulated-security-architect opus
        simulated-sre opus
        simulated-tech-lead opus
        simulated-product-owner opus
    Detailed Design Phase — 13
      Lead
        detailed-design-lead opus
      Design Agents
        component-designer opus
        data-model-designer opus
        sdk-designer opus
        interface-designer sonnet
        algorithm-designer opus
        concurrency-designer sonnet
        coding-guidelines-generator sonnet
      Validator
        guardrail-validator sonnet
      Reviewers
        simulated-senior-developer opus
        simulated-dba opus
        simulated-qa-lead opus
        simulated-security-engineer opus
    Implementation Phase — 13
      Lead
        implementation-lead opus
      Core Agents
        sdk-implementor sonnet
        migration-generator sonnet
        build-config-generator sonnet
        code-generator sonnet
        test-generator sonnet
        code-reviewer sonnet
        refactoring-agent sonnet
        documentation-agent sonnet
      Reviewers
        simulated-senior-engineer opus
        simulated-security-reviewer opus
        simulated-qa-engineer opus
        simulated-devops-reviewer opus
    Testing Phase — 16
      Lead
        testing-lead opus
      Core Agents
        test-planner sonnet
        unit-test-agent sonnet
        integration-test-agent sonnet
        e2e-test-agent opus
        performance-test-agent opus
        security-test-agent opus
        contract-test-agent sonnet
        test-data-agent sonnet
        mutation-test-agent opus
        defect-analyzer sonnet
      Reviewers
        simulated-qa-manager opus
        simulated-performance-engineer opus
        simulated-security-tester opus
        simulated-uat-stakeholder opus
        simulated-sdet-lead opus
    Frontend Phase — 17
      Lead
        frontend-lead opus
      Design & Foundation
        ui-architect sonnet
        figma-analyzer sonnet
        theme-generator sonnet
        api-hook-generator sonnet
        state-architect sonnet
        i18n-generator sonnet
        frontend-build-config sonnet
      Implementation
        component-generator sonnet
        page-generator sonnet
        form-generator sonnet
        websocket-handler sonnet
      Quality
        frontend-test-generator sonnet
        frontend-code-reviewer sonnet
        a11y-auditor sonnet
      Reviewers
        simulated-ux-reviewer opus
        simulated-frontend-lead opus
    Feedback Phase — 6
      Telemetry
        metrics-collector sonnet
      Analysis
        phase-retrospector sonnet
        root-cause-tracer sonnet
        improvement-planner sonnet
      Evolution
        learning-engine opus
        baseline-manager sonnet
```

---

## 12. Frontend Data Layer Architecture

```mermaid
flowchart TB
    subgraph Server["Backend (via API Gateway)"]
        API["REST API<br/>OpenAPI 3.1"]
        WSS["WebSocket<br/>Server Push"]
    end

    subgraph Frontend["Frontend Data Layers"]
        subgraph TQ["TanStack Query v5"]
            CRUD["Simple CRUD<br/>cache + mutations"]
        end

        subgraph DUCKDB["DuckDB WASM"]
            LIST["Listing Pages<br/>50+ records<br/>client-side sort/filter"]
        end

        subgraph REDUX["Redux Toolkit"]
            UI["UI State Only<br/>filters, selections,<br/>sidebar, modals"]
        end

        subgraph SYNC["SyncManager"]
            BRIDGE["WebSocket → DuckDB<br/>version tracking<br/>delta application"]
        end

        subgraph MEM["Memory"]
            AUTH["Auth Tokens<br/>HttpOnly cookie +<br/>in-memory only"]
        end
    end

    API -->|"fetch/mutate"| CRUD
    API -->|"initial load"| DUCKDB
    WSS -->|"real-time diffs"| BRIDGE
    BRIDGE -->|"delta inserts"| DUCKDB
    CRUD -.->|"NEVER server data"| REDUX
    AUTH -.->|"NEVER in Redux<br/>NEVER in DuckDB<br/>NEVER in localStorage"| REDUX

    style TQ fill:#e3f2fd
    style DUCKDB fill:#e8f5e9
    style REDUX fill:#fff3e0
    style SYNC fill:#f3e5f5
    style MEM fill:#fce4ec
```

---

## 13. Quality Score & Feedback Formula

```mermaid
flowchart LR
    subgraph Formula["Quality Score (0.0 - 1.0)"]
        C["Completeness<br/>25%<br/>All outputs present?"]
        R["Review Severity<br/>30%<br/>Critical/High findings"]
        G["Guardrail Pass<br/>20%<br/>First-try pass rate"]
        RW["Rework Score<br/>15%<br/>Retry count"]
        D["Downstream Impact<br/>10%<br/>Assumptions/conflicts"]
    end

    C & R & G & RW & D --> QS["quality_score<br/>= C×0.25 + R×0.30<br/>+ G×0.20 + RW×0.15<br/>+ D×0.10"]

    QS -->|">= 0.6"| OK["Healthy"]
    QS -->|"< 0.6"| ATTN["Needs Attention"]
    QS -->|"< 0.5 + retries left"| RERUN["Consider Re-run"]
    QS -->|"= 0.0"| FAIL["Failed Agent"]

    style QS fill:#ff6b6b,color:#fff
    style OK fill:#e8f5e9
    style ATTN fill:#fff3e0
    style FAIL fill:#fce4ec
```

---

## 14. State Management & Resume Protocol

```mermaid
stateDiagram-v2
    [*] --> CheckManifest: Phase starts

    CheckManifest --> NoManifest: File not found
    CheckManifest --> InProgress: status = in-progress
    CheckManifest --> Completed: status = completed

    NoManifest --> StartFresh: Generate run_id
    Completed --> Archive: Move to runs/run_id/
    Archive --> StartFresh
    InProgress --> ResumeFromCheckpoint: Read last completed wave

    StartFresh --> Wave1
    ResumeFromCheckpoint --> Wave1: if wave1 incomplete
    ResumeFromCheckpoint --> Wave2: if wave1 complete
    ResumeFromCheckpoint --> Wave3: if wave2 complete

    Wave1 --> Wave1Check: Wave 1 done
    Wave1Check --> Wave2: min agents met
    Wave1Check --> Halt: BLOCKER - min not met

    Wave2 --> Wave2Check: Wave 2 done
    Wave2Check --> Wave3: min agents met
    Wave2Check --> Degraded: proceed with gaps

    Wave3 --> ReviewLoop: Reviews collected
    ReviewLoop --> Rework: blockers found & iterations < 2
    Rework --> ReviewLoop: re-review
    ReviewLoop --> Synthesize: no blockers OR iterations >= 2

    Synthesize --> FinalReport: Write phase report
    FinalReport --> PhaseComplete: Update manifest
    PhaseComplete --> [*]
    Halt --> [*]

    Degraded --> Wave3
```

---

## 15. Ownership & Conflict Resolution

```mermaid
flowchart TB
    subgraph Conflict["Conflict Detected"]
        A1[Agent A writes output]
        A2[Agent B writes conflicting output]
    end

    A1 & A2 --> DETECT["Agent discovers conflict"]
    DETECT -->|"ESCALATION: CONFLICT"| LEAD["Phase Lead Agent"]

    LEAD --> CHECK["Check Ownership Matrix<br/>CLAUDE.md Rule #7"]
    CHECK --> OWNER["Domain Owner<br/>has final say"]
    CHECK --> CONSULTED["Consulted Agent<br/>must align"]

    OWNER --> DECIDE["Lead logs decision<br/>tags: conflict-resolution"]
    CONSULTED -->|"updates output"| ALIGN["Outputs aligned"]

    DECIDE --> ALIGN

    subgraph Safety["If Lead Cannot Resolve"]
        OPEN["Flag as open question<br/>in phase report"]
    end

    LEAD -->|"cannot resolve"| OPEN

    style LEAD fill:#ff6b6b,color:#fff
    style OWNER fill:#e8f5e9
    style CONSULTED fill:#fff3e0
```

---

## 16. Complete Pipeline Sequence

```mermaid
sequenceDiagram
    participant U as User
    participant AL as architecture-lead
    participant DDL as detailed-design-lead
    participant IL as implementation-lead
    participant TL as testing-lead
    participant FL as frontend-lead
    participant FB as Feedback Pipeline
    participant FS as File System

    U->>AL: /run-architecture
    activate AL
    AL->>FS: Create run-manifest.json
    AL->>AL: Wave 1 (system-decomposer)
    AL->>AL: Wave 2 (4 design agents parallel)
    AL->>AL: Wave 3 (5 reviewers parallel)
    AL->>FS: Write ARCHITECTURE.md + OpenAPI specs
    AL->>FB: metrics-collector (post-wave)
    AL->>FB: phase-retrospector (post-phase)
    deactivate AL

    par Backend Track
        U->>DDL: /run-detailed-design
        activate DDL
        DDL->>FS: Read architecture outputs
        DDL->>FS: Create run-manifest.json
        DDL->>DDL: Wave 1-4 (8 agents + 5 reviewers)
        DDL->>FS: Write DETAILED-DESIGN.md
        DDL->>FB: metrics + retrospective
        deactivate DDL

        U->>IL: /run-implementation
        activate IL
        IL->>FS: Read detailed-design outputs
        IL->>IL: Wave 1-6 (9 agents + 4 reviewers)
        IL->>FS: Write src/ + IMPLEMENTATION-REPORT.md
        IL->>FB: metrics + retrospective
        deactivate IL

        U->>TL: /run-testing
        activate TL
        TL->>FS: Read src/ + designs + requirements
        TL->>TL: Wave 1-7 (11 agents + 5 reviewers)
        TL->>FS: Write TESTING-REPORT.md
        deactivate TL
    and Frontend Track
        U->>FL: /run-frontend
        activate FL
        FL->>FS: Read architecture/api/ + lib/motadata-react-library/
        FL->>FL: Wave 1-6 (15 agents + 2 reviewers)
        FL->>FS: Write src/frontend/ + e2e/ + FRONTEND-REPORT.md
        deactivate FL
    end

    Note over TL,FB: SubagentStop hooks auto-trigger
    Note over FL,FB: SubagentStop hooks auto-trigger

    activate FB
    FB->>FB: Wave 1: metrics-collector (all 5 phases)
    FB->>FB: Wave 2: phase-retrospector
    FB->>FB: Wave 3: root-cause-tracer + improvement-planner
    FB->>FB: Wave 4: learning-engine + baseline-manager
    FB->>FS: Write telemetry, baselines, prompt patches
    FB-->>AL: Learned patterns for next run
    deactivate FB
```

---

## 17. Guardrail Distribution

```mermaid
flowchart LR
    subgraph DD["Detailed Design<br/>5 scripts"]
        G1["naming-conventions"]
        G2["interface-compat"]
        G3["schema-validation"]
        G4["dependency-cycle"]
        G5["guardrail-runner"]
    end

    subgraph IMPL["Implementation<br/>9 scripts"]
        G6["compile-check"]
        G7["lint-check"]
        G8["test-check"]
        G9["coverage-check"]
        G10["security-scan"]
        G11["secret-scan"]
        G12["license-check"]
        G13["migration-check"]
        G14["impl-runner"]
    end

    subgraph TEST["Testing<br/>14 scripts"]
        G15["unit-test-gate"]
        G16["coverage-gate"]
        G17["integration-test-gate"]
        G18["contract-test-gate"]
        G19["performance-gate"]
        G20["+ 9 more"]
    end

    subgraph FE["Frontend<br/>10 scripts"]
        G21["tsc-check"]
        G22["eslint-check"]
        G23["vitest-check"]
        G24["coverage-check"]
        G25["bundle-size"]
        G26["license-check"]
        G27["secret-scan"]
        G28["a11y-check"]
        G29["api-contract-check"]
        G30["fe-runner"]
    end

    DD --> IMPL --> TEST
    IMPL -.-> FE

    style DD fill:#e8f5e9
    style IMPL fill:#e3f2fd
    style TEST fill:#f3e5f5
    style FE fill:#fff3e0
```
