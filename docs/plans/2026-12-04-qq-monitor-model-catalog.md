# QQ Model Monitor Model Catalog Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add an admin-only Passion API model catalog to the QQ group model monitor page, with per-group model selection and safe transient API key handling.

**Architecture:** Keep the existing group-monitor configuration and bot sync contract. Add an admin-only backend proxy for the fixed Passion API `/v1/models` endpoint; pass the key only for the request and never persist or log it. Update the Vue panel to fetch/search the catalog, select models independently per group, and save selections through the existing config API.

**Tech Stack:** Go, Gin, Vue 3, TypeScript, Vitest, Go `httptest`.

---

### Task 1: Add a protected model-catalog proxy

**Files:**
- Modify: `backend/internal/handler/admin/qq_model_monitor_handler.go`
- Modify: `backend/internal/server/routes/admin.go`
- Test: `backend/internal/handler/admin/qq_model_monitor_handler_test.go` (or existing adjacent handler test file)

**Step 1: Write failing handler tests**

Cover valid model-list response mapping, missing key rejection, upstream error sanitization, and admin-only route protection. Use an injected/test HTTP transport or an `httptest.Server`; never call the real Passion API.

**Step 2: Run focused tests and confirm failure**

Run: `cd backend && go test -p 2 ./internal/handler/admin -run 'TestQQModelMonitor.*Models' -count=1`
Expected: FAIL because the handler and route do not exist.

**Step 3: Implement minimal proxy**

Add `POST /api/v1/admin/qq-model-monitor/models` accepting only `api_key`. Call the fixed `https://api.passionapi.com/v1/models` endpoint with `Authorization: Bearer <key>` and a bounded timeout. Parse model IDs, deduplicate them, limit response size, and return only generic errors. Do not log request headers/body or persist the key. Keep dependency injection narrow so tests can replace the transport/endpoint.

**Step 4: Verify focused tests pass**

Run the focused Go command again and expect all tests to pass.

### Task 2: Add frontend API and per-group model picker

**Files:**
- Modify: `frontend/src/api/admin/qqModelMonitor.ts`
- Modify: `frontend/src/components/admin/workbench/QQModelMonitorPanel.vue`
- Modify: `frontend/src/i18n/locales/zh/qqModelMonitor.ts`
- Modify: `frontend/src/i18n/locales/en/qqModelMonitor.ts`
- Test: `frontend/src/api/__tests__/admin.qqModelMonitor.spec.ts`
- Test: `frontend/src/components/admin/workbench/__tests__/QQModelMonitorPanel.spec.ts`

**Step 1: Write failing API and component tests**

Test that the API helper posts the key to the admin proxy; the component fetches the catalog on demand, searches case-insensitively, selects/removes models per group, preserves configured models missing from the latest catalog, and saves the exact per-group selections. Assert the key is not part of the saved monitor config.

**Step 2: Run focused frontend tests and confirm failure**

Run: `cd frontend && pnpm vitest run src/api/__tests__/admin.qqModelMonitor.spec.ts src/components/admin/workbench/__tests__/QQModelMonitorPanel.spec.ts`
Expected: FAIL because the catalog API and picker are not implemented.

**Step 3: Implement UI and API helper**

Add a password input that is held only in component memory, a fetch action, loading/error/empty states, search, and model-selection controls within each configured group card. Use the existing save API and display group ID/name, enabled state, current monitored models, and last probe status. Keep manual group addition for empty local config and explain the empty state accurately. Clear the key when the component unmounts.

**Step 4: Verify focused tests pass**

Run the focused Vitest command and expect all assertions to pass.

### Task 3: Verify integrated behavior

**Files:**
- No additional files unless a focused test exposes a gap.

**Step 1: Run targeted frontend checks**

Run the two focused Vitest files and the frontend type-check script used by this repository.

**Step 2: Run targeted backend checks**

Run: `cd backend && go test -p 2 ./internal/handler/admin ./internal/server/routes`

**Step 3: Inspect final diff and safety properties**

Run `git diff --check`; inspect that no API key is persisted, echoed, logged, or included in monitor-save payloads. Do not run full repository tests/builds unless needed after a relevant failure.
