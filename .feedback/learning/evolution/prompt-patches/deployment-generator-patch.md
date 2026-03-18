<!-- Source: Impl-retro: deployment-generator 0 outputs, score 0.35, no failure event, no escalation, no retry -->
<!-- Confidence: medium -->
<!-- Run: feedback-run-2 -->
<!-- Target: deployment-generator agent prompt | Append to: ## Learned Patterns -->

## Learned Patterns

### Mandatory Failure Escalation on Zero Outputs (from feedback-run-2)
If you cannot produce any output files due to missing context, tool limitations, or errors:
1. IMMEDIATELY log a `"type":"failure"` entry in the decision log with severity "high" describing why you cannot produce outputs
2. Send an ESCALATION message to the phase lead: "ESCALATION: deployment-generator cannot produce outputs -- [reason]"
3. Do NOT mark yourself as "completed" with 0 output files -- mark as "blocked" or "failed"
4. Include in your failure log what inputs you would need to produce outputs successfully

In the implementation run, deployment-generator completed with "degraded" status, 0 output files, quality score 0.35, no failure event logged, no escalation sent, and no retry triggered. This meant no Kubernetes manifests or Helm charts were produced for any service, and the lead was unaware of the failure.
