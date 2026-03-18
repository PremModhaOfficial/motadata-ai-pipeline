# Observability Logging Schemas

All agents MUST append to their phase's `decisions/decision-log.jsonl`. Six entry types exist.

## Decision Entries

For every architectural decision:
```json
{"run_id":"<from-run-manifest>","type":"decision","timestamp":"<ISO-8601>","agent":"<agent-name>","phase":"<decomposition|api-design|infrastructure|database|patterns|review>","decision":"<what was decided>","rationale":"<why this over alternatives>","alternatives_considered":["<alt1>","<alt2>"],"trade_offs":"<what is sacrificed>","confidence":"<high|medium|low>","status":"<success|failed|retried|degraded>","context":"<input that led to this>","impacts":["<affected-agents-or-artifacts>"],"reversibility":"<easy|moderate|hard|irreversible>","tags":["<tag1>","<tag2>"]}
```

**Phase-specific `phase` field values:**

| Phase | Valid Values |
|---|---|
| Architecture | `decomposition`, `api-design`, `infrastructure`, `database`, `patterns`, `review` |
| Detailed Design | `component-design`, `interface-design`, `data-model`, `algorithm`, `concurrency`, `sdk-design`, `coding-guidelines`, `review` |
| Implementation | `sdk-impl`, `service-impl`, `test-impl`, `refactoring`, `build-config`, `review` |
| Testing | `test-planning`, `unit-test`, `integration-test`, `e2e-test`, `performance-test`, `security-test`, `contract-test`, `test-data`, `mutation-test`, `defect-analysis`, `review` |
| Frontend | `ui-architecture`, `design-analysis`, `theme`, `api-integration`, `state-design`, `i18n`, `build-config`, `component-impl`, `page-impl`, `form-impl`, `websocket`, `testing`, `review` |
| Feedback | Uses telemetry schema (`.feedback/metrics/agent-telemetry.jsonl`), not decision-log.jsonl |

## Lifecycle Entries

At agent start AND completion/failure:
```json
{"run_id":"<from-run-manifest>","type":"lifecycle","timestamp":"<ISO-8601>","agent":"<agent-name>","event":"<started|completed|failed|retried>","wave":"<0|1|1.5|2|3|4|5|6>","outputs":["<list-of-files-written>"],"duration_seconds":"<elapsed>","error":"<error-description-if-failed>"}
```

## Communication Entries

For every meaningful agent-to-agent exchange:
```json
{"run_id":"<from-run-manifest>","type":"communication","timestamp":"<ISO-8601>","from_agent":"<sender>","to_agent":"<recipient|*>","wave":"<N>","channel":"<message|context-file|escalation>","severity":"<critical|high|normal|low>","topic":"<short subject>","content_summary":"<1-2 sentence summary>","references":["<file-paths-or-decision-ids>"],"requires_response":true,"response_status":"<pending|acknowledged|resolved|ignored>","tags":["<assumption|conflict|dependency|blocker>"]}
```
Log when: sending/receiving task assignments, escalations, conflict reports, assumption notifications, cross-agent dependency requests, and review relay messages. Do NOT log trivial status pings.

## Event Entries

For major/minor happenings during agent work:
```json
{"run_id":"<from-run-manifest>","type":"event","timestamp":"<ISO-8601>","agent":"<agent-name>","wave":"<N>","severity":"<major|minor|info>","category":"<input-read|output-write|validation|compilation|test-run|tool-call|dependency-resolution|assumption|skip|retry|workaround>","title":"<short description>","detail":"<what happened and why>","artifacts":["<files-read-or-written>"],"duration_ms":null,"outcome":"<success|warning|error|skipped>","parent_event_id":"<optional, for nested events>"}
```
Log when: reading critical inputs, writing outputs, running validations/compilations/tests, resolving dependencies, making assumptions, skipping optional work, retrying after errors, or applying workarounds. Use `severity: "major"` for events that change the agent's approach; `"minor"` for routine progress; `"info"` for context.

## Failure Entries

For rich failure context — replaces sparse lifecycle errors:
```json
{"run_id":"<from-run-manifest>","type":"failure","timestamp":"<ISO-8601>","agent":"<agent-name>","wave":"<N>","failure_type":"<timeout|missing-input|validation-error|compilation-error|test-failure|dependency-failure|tool-error|resource-limit>","severity":"<critical|high|medium|low>","title":"<short description>","detail":"<what failed and why>","error_output":"<first 500 chars of error output>","partial_outputs":["<files-written-before-failure>"],"attempted_recovery":"<none|retry|fallback|skip|manual>","recovery_successful":null,"blocked_agents":["<agents-waiting-on-this>"],"root_cause_hint":"<agent's best guess at why>","related_decision_id":"<if failure relates to a logged decision>"}
```
Log when: any operation fails (compilation, test run, file read, tool call, timeout). Always log BEFORE attempting recovery so the failure is captured even if recovery succeeds. The lifecycle `"event":"failed"` entry is still required for agent-level failures; failure entries provide granular detail for individual operations within an agent's run.

## Refactor Entries

For post-review/post-failure changes:
```json
{"run_id":"<from-run-manifest>","type":"refactor","timestamp":"<ISO-8601>","agent":"<agent-name>","wave":"<N>","trigger":"<review-finding|test-failure|guardrail-failure|escalation|self-improvement>","trigger_source":"<agent-or-script that triggered this>","trigger_reference":"<finding-id|defect-id|guardrail-name>","files_changed":["<modified-files>"],"change_summary":"<what was changed>","before_state":"<brief description of old approach>","after_state":"<brief description of new approach>","severity":"<major|minor>","confidence":"<high|medium|low>","regression_risk":"<none|low|medium|high>"}
```
Log when: modifying outputs after a review finding, fixing code after a test failure, updating artifacts after a guardrail failure, or changing approach after an escalation.

## Entry Limits (per agent per run)

| Type | Limit | Rationale |
|---|---|---|
| `decision` | 15 | Architectural/design choices — consolidate minor ones |
| `lifecycle` | Unlimited | Agent start/end/retry — low volume |
| `communication` | 20 | Cap chattiness — log meaningful exchanges only |
| `event` | 30 (max 10 major, 20 minor/info) | Most granular type — cap to prevent noise |
| `failure` | 10 | Failures should be exceptional |
| `refactor` | 10 | Typically one per review finding |

The `run_id` is generated by the phase lead and stored in the phase's `state/run-manifest.json`. ALL agents MUST read the run_id from the manifest before logging.
