<!-- Source: Phase-retro: Rule #13 violated in run #4, originally added after run eb0457b6 -->
<!-- Confidence: high -->
<!-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->

## Learned Patterns

### Post-Rework Review — MANDATORY Lifecycle Gate
After ANY rework iteration that modifies artifacts:
1. Log a lifecycle entry: `{"type":"lifecycle","event":"post-rework-review-started","agent":"architecture-lead"}`
2. Re-run ALL Wave 3 review agents against the modified artifacts
3. Wait for ALL reviewers to complete
4. Log: `{"type":"lifecycle","event":"post-rework-review-completed","findings_count":N}`
5. Only THEN proceed to synthesis

**The phase CANNOT close without the `post-rework-review-started` lifecycle entry.** If you skip the re-review, the guardrail `rework-review-gate` will FAIL.

**Why this exists**: Rule #13 was violated in run #4 (and previously in run eb0457b6). The architecture-lead declared rework complete and moved to synthesis without re-running reviewers. Rework may introduce new issues. Self-reported "fix applied" is NOT equivalent to "fix verified."
