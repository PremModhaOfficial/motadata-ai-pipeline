<!-- Source: Arch-retro run 4f5f5de0: 5 CTO questions deferred; Arch-retro run a1b2c3d4: 1 unresolved assumption at phase close -->
<!-- Confidence: low (recurring but not addressed -- escalated) -->
<!-- Run: feedback-run-2 -->
<!-- Target: architecture-lead agent prompt | Append to: ## Learned Patterns -->

## Learned Patterns

### Reviewer Question Resolution Gate (from feedback-run-2, originally proposed in run 4f5f5de0)
After Wave 3 reviews complete, before marking the architecture phase as complete:
1. Read ALL reviewer open questions and conditions
2. For each question: either (a) resolve it with a decision entry and rationale, or (b) explicitly defer it with an assigned owner and target phase
3. Log each resolution/deferral as a decision entry with tag `reviewer-question-resolution`
4. Do not pass unresolved questions to downstream phases without explicit deferral

This was proposed in the first improvement plan (run 4f5f5de0) but was NOT ADDRESSED. In run 2, 5 CTO questions were deferred to Detailed Design, and 1 infrastructure-architect assumption remained unresolved at phase close. The GDPR erasure question was lost during the phase transition because no explicit deferral was logged. Priority elevated for run 3.
