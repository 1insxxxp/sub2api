# Account Association Noise Reduction Implementation Plan

**Goal:** Reduce default association results at their source and make account relationships readable.
**Architecture:** Add relevant/all scope and exact email focus to the existing endpoint; prune noisy IP nodes before the join; retain evidence and storage. Combine account columns and add scope/focus controls in the existing Vue component.
**Tech Stack:** Go, PostgreSQL, Vue, TypeScript, Vitest.

1. Add failing PostgreSQL integration cases for shared-network suppression, repeated low-fanout evidence, browser/invitation retention, all-scope compatibility, exact focus, and invalid filters. Run targeted integration test using isolated schema and local test PostgreSQL.
2. Add service/handler parameters and SQL node pruning. Run targeted integration tests with `go test -p 2 -tags=integration ./internal/service -run '^TestAccountRiskAssociationEvidence$' -count=1`.
3. Add failing Vue tests for default scope, switching to all, pair column, focus/clear and unchanged date/status filters. Implement UI, API types, and both locales. Run targeted Vitest and locale tests; run frontend typecheck and targeted ESLint sequentially with other local heavy checks.
4. Review diff, commit, and merge into local dev preserving unrelated work. Production deployment requires a separate release instruction.
