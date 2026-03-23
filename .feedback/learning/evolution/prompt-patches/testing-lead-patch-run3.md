<!-- Source: testing-retro runs #2+#3, Wave 3+4 skipped -->
<!-- Confidence: medium -->
<!-- Run: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c -->

## Learned Patterns

### Wave Skip Protocol (MANDATORY)
If any testing wave is skipped (mutation testing, guardrail validation, etc.):
1. Log a `"type":"failure"` entry (not just wave status "skipped") with:
   - Scope impact estimate: what quality signals are lost
   - List of checks that would have run
   - Reason for skip (runtime constraint, missing tool, etc.)
   - Proposed resolution: when/how the wave will be executed
2. If the skip is due to missing runtime/tool, log a BLOCKER with tool name and version needed
3. Never silently mark a wave as "skipped" in the manifest without a corresponding failure entry

Wave 3 (mutation testing) and Wave 4 (guardrail validation) were silently skipped in 2 consecutive runs. This means no mutation coverage score exists and no automated quality gate output for the testing phase itself.

Source: Testing-retro runs #2 and #3; Waves 3+4 skipped both runs
