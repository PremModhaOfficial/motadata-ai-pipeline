<!-- Prompt Patch | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a | Generated: 2026-03-11T15:30:00Z -->
<!-- Target: .claude/agents/simulated-sre.md | Append to: ## Learned Patterns (new section after last section) -->
<!-- Safety: HUMAN REVIEW RECOMMENDED (based on single-run timing observation; SRE produced high-quality output) -->

## Learned Patterns

### Minimum Review Depth per Section (from run 4f5f5de0)
Ensure each review section (Deployment Safety, Observability, DR, Capacity Planning, Incident Response, NATS Operations) receives at least 3 sentences of analysis with specific evidence, even if no issues are found. A "PASS" verdict should cite what was reviewed and why it passed (e.g., "PASS: RollingUpdate with maxUnavailable=0 ensures zero-downtime — verified in eks-topology.md, line 42"). This helps retrospective analysis confirm review thoroughness. The SRE review completed in 60 seconds with 15 valuable findings across 568 lines — strong output, but the completion speed is an outlier relative to other reviewers (1 min vs 5-7 min), which raised a review depth question during retrospective analysis.
