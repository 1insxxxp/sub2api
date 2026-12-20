# User Model Ranking Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a user-facing model ranking page that ranks accessible models by successful usage while exposing only model, group, rank, and anonymized heat information.

**Architecture:** Add one aggregated usage query behind `GET /api/v1/usage/model-ranking`, scoped to the current user's active visible groups and a validated 24-hour, 7-day, or 30-day range. The service computes stable ranks and heat levels from the query result, then returns a privacy-safe DTO. Add a route, sidebar entry, API client, and responsive page that follows the existing user workspace visual system.

**Tech Stack:** Go, Gin, GORM/raw SQL repository patterns, Vue 3, TypeScript, Pinia/i18n, Vitest where available, pnpm typecheck and ESLint.

---

### Task 1: Add failing backend tests for ranking rules

**Files:**
- Create: `backend/internal/service/model_ranking_service_test.go`
- Create or modify: `backend/internal/repository/usage_log_repo_model_ranking_test.go`

**Step 1: Write failing tests**

Cover range validation, successful-cost filtering, visible-group filtering, stable ordering, heat ratio/level calculation, and absence of raw usage fields from the response DTO.

**Step 2: Run tests to verify failure**

Run: `cd backend && go test -p 2 ./internal/service ./internal/repository -run 'ModelRanking|model ranking' -count=1`

Expected: FAIL because the ranking service and repository method do not exist.

---

### Task 2: Implement the backend repository and service

**Files:**
- Modify: `backend/internal/repository/usage_log_repo.go`
- Create: `backend/internal/repository/usage_log_repo_model_ranking.go`
- Create: `backend/internal/service/model_ranking_service.go`
- Modify: `backend/internal/service/account_usage_service.go` if the repository dependency is wired there

**Step 1: Add the aggregated query**

Group by `requested_model` and `group_id`, join groups for the display name, filter to successful records with `actual_cost > 0`, constrain the time range, and accept only visible group IDs.

**Step 2: Add the service projection**

Validate `24h`, `7d`, and `30d`, sort deterministically, calculate heat ratio and five-level heat, assign ranks, and return only the privacy-safe fields.

**Step 3: Run the focused tests**

Run: `cd backend && go test -p 2 ./internal/service ./internal/repository -run 'ModelRanking|model ranking' -count=1`

Expected: PASS.

---

### Task 3: Add the user API handler and route

**Files:**
- Modify: `backend/internal/handler/usage_handler.go`
- Modify: `backend/internal/server/routes/user.go`
- Add handler tests near existing usage handler tests if present

**Step 1: Add `GET /api/v1/usage/model-ranking`**

Read the authenticated user ID, parse the optional `range` query parameter with `7d` as default, fetch visible groups through the existing API key permission service, and return the privacy-safe ranking response.

**Step 2: Add handler tests**

Verify default range, rejected range, and response shape.

**Step 3: Run focused backend tests**

Run: `cd backend && go test -p 2 ./internal/handler ./internal/server/routes -run 'ModelRanking|model ranking' -count=1`

Expected: PASS.

---

### Task 4: Add frontend API and page tests first

**Files:**
- Create: `frontend/src/api/modelRanking.test.ts`
- Create: `frontend/src/views/user/ModelRankingView.test.ts`

**Step 1: Write failing tests**

Cover default 7-day request, range switching, model/group filtering, empty state, error retry, and desktop/mobile data presentation.

**Step 2: Run tests to verify failure**

Run: `cd frontend && pnpm vitest run src/api/modelRanking.test.ts src/views/user/ModelRankingView.test.ts`

Expected: FAIL because the API module and view do not exist.

---

### Task 5: Implement frontend API, route, navigation, and page

**Files:**
- Create: `frontend/src/api/modelRanking.ts`
- Create: `frontend/src/views/user/ModelRankingView.vue`
- Modify: `frontend/src/router/index.ts`
- Modify: `frontend/src/components/layout/AppSidebar.vue`
- Modify: `frontend/src/i18n/locales/zh/index.ts`
- Modify: `frontend/src/i18n/locales/en/index.ts`
- Modify: `frontend/src/styles/user-workspace.css` only when shared styles are necessary

**Step 1: Implement the API client**

Expose typed `fetchModelRanking(range)` with `7d` as the default.

**Step 2: Implement the responsive page**

Use a compact toolbar with range controls and search. Desktop uses a dense table. Mobile uses compact cards. Display model name, group name, rank, heat level, and heat bar only. Add loading, retryable error, and empty states. Respect dark mode and reduced motion.

**Step 3: Wire route and sidebar**

Place the route at `/model-ranking` and the sidebar item after usage history.

**Step 4: Run frontend tests**

Run: `cd frontend && pnpm vitest run src/api/modelRanking.test.ts src/views/user/ModelRankingView.test.ts`

Expected: PASS.

---

### Task 6: Verify, format, and commit

**Files:**
- All files from Tasks 1–5

**Step 1: Format Go code**

Run: `gofmt -w <changed Go files>`.

**Step 2: Run focused checks**

Run backend focused tests, frontend focused tests, `cd frontend && pnpm typecheck`, and ESLint on changed frontend files. Avoid starting a second heavy Go check if another local worktree is already running one.

**Step 3: Review the diff**

Run: `git diff --check`, inspect the route, query, response DTO, and responsive layout.

**Step 4: Commit**

```bash
git add backend frontend docs/plans/2026-12-13-model-ranking.md
git commit -m "feat: add user model ranking"
```

**Step 5: Merge into local dev**

From `/Users/alien/Documents/sub2`, preserve unrelated uncommitted files, fast-forward or merge the feature commit into local `dev`, then run the relevant verification from the main worktree.
