# 签到关联证据门槛 Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add configurable, privacy-preserving evidence thresholds for holding suspicious same-day check-in rewards.

**Architecture:** Extend the shared account-risk settings with a threshold and browser requirement. Reuse the existing association query and check-in review transaction, folding the five IP reasons into one evidence category before making the decision. Keep association reporting unchanged and apply the new rule only in enforce/strict modes.

**Tech Stack:** Go, Ent/SQL migrations, PostgreSQL, Vue 3, Vitest.

---

### Task 1: Add settings and migration

**Files:**
- Create: `backend/migrations/280_checkin_association_threshold.sql`
- Modify: `backend/internal/service/account_risk_config.go`
- Test: `backend/internal/service/account_risk_config_test.go`

**Step 1:** Add failing tests for defaults, valid values 1..3, and invalid threshold/browser requirement combinations.

**Step 2:** Run `go test -p 2 ./backend/internal/service -run 'Test.*AccountRiskConfig'` and confirm the new tests fail.

**Step 3:** Add `AssociationThreshold int` and `AssociationRequireBrowser bool`, read/write shared settings, validate the range, and add migration-safe defaults.

**Step 4:** Run the focused tests and confirm they pass.

**Step 5:** Commit with `git commit -m "feat: configure checkin association threshold"`.

### Task 2: Implement evidence folding and threshold decision

**Files:**
- Modify: `backend/internal/service/checkin_strict_risk.go`
- Modify: `backend/internal/service/checkin_service.go`
- Test: `backend/internal/service/checkin_strict_risk_test.go`
- Test: `backend/internal/service/checkin_strict_risk_integration_test.go`

**Step 1:** Add failing cases for IP-only, invitation-only, IP+invitation, browser+IP, and browser+IP+invitation.

**Step 2:** Run the focused check-in risk tests and confirm the threshold cases fail.

**Step 3:** Add a query/helper that maps the existing reason names to `ip`, `browser`, and `invitation`, counts distinct categories, requires browser when configured, and creates the existing pending review only after the threshold is reached.

**Step 4:** Preserve observe behavior, strict confirmed-identity behavior, whitelist bypasses, snapshots, and same-day concurrency locks.

**Step 5:** Run `go test -p 2 ./backend/internal/service -run 'Test(Checkin|AccountRisk)'` and confirm all focused tests pass.

**Step 6:** Commit with `git commit -m "fix: gate checkin review by independent evidence"`.

### Task 3: Expose administrator configuration

**Files:**
- Modify: `backend/internal/handler/admin/account_risk_associations.go`
- Modify: `frontend/src/api/admin/checkinRisk.ts`
- Modify: `frontend/src/components/admin/checkin/CheckinRiskPanel.vue`
- Test: `frontend/src/components/admin/checkin/__tests__/CheckinRiskPanel.spec.ts`

**Step 1:** Add failing API and component tests for loading, editing, saving, and validation messages.

**Step 2:** Run the focused Vitest file and confirm the new assertions fail.

**Step 3:** Extend the existing config endpoint and compact risk panel with threshold and browser requirement controls, including concise explanations of the three evidence categories.

**Step 4:** Run the component test and typecheck for the affected frontend package.

**Step 5:** Commit with `git commit -m "feat: expose checkin evidence threshold settings"`.

### Task 4: Full verification and local dev integration

**Files:**
- Modify: `docs/plans/2026-12-01-checkin-association-threshold-design.md`

**Step 1:** Run focused Go tests, frontend tests, and migration checks one group at a time, respecting `AGENTS.md` concurrency limits.

**Step 2:** Review the diff for privacy leakage, default behavior, and strict-mode compatibility.

**Step 3:** Merge the verified commits into `/Users/alien/Documents/sub2` branch `dev`, preserving unrelated work.

**Step 4:** Run the local dev smoke checks and report the commit, tests, and that production was not deployed.
