# Revenue Command Center Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Refactor the administrator revenue page into a clear 3D command-center dashboard while preserving all current data and interactions.

**Architecture:** Keep the existing monthly report API and calculations. Replace the shallow Three.js ribbon with one perspective, depth-based daily revenue plot; retain Chart.js for the all-groups mini-trend grid and improve metric hierarchy and responsive console styling.

**Tech Stack:** Vue 3, TypeScript, Three.js, Chart.js, Vitest, Vue Test Utils, pnpm.

---

### Task 1: Lock down key display and interaction behavior

**Files:**
- Test: `frontend/src/components/admin/workbench/__tests__/commissionTrendScene.spec.ts`
- Test: `frontend/src/components/admin/workbench/__tests__/SubAdminCommissionCalendar.spec.ts`
- Test: `frontend/src/components/admin/workbench/__tests__/SubAdminCommissionGroupStats.spec.ts` (create only if needed)

**Steps:**
1. Add focused assertions for a perspective/volume plot's point mapping, axis labels, and selected-day hit testing using the existing scene test harness.
2. Add/adjust component assertions that both monthly metrics remain visible and every group remains rendered without pagination.
3. Run only the touched component/unit tests and confirm any new expectations fail before changing implementation.

### Task 2: Rebuild the main 3D daily revenue plot

**Files:**
- Modify: `frontend/src/components/admin/workbench/commissionTrendScene.ts`
- Modify: `frontend/src/components/admin/workbench/CommissionTrendScene.vue`
- Modify: `frontend/src/components/admin/workbench/SubAdminCommissionTrendChart.vue`
- Test: `frontend/src/components/admin/workbench/__tests__/commissionTrendScene.spec.ts`
- Test: `frontend/src/components/admin/workbench/__tests__/CommissionTrendScene.component.spec.ts`

**Steps:**
1. Replace the flat extruded ribbon with perspective-based 3D bars or a faceted terrain surface anchored to a visible floor grid.
2. Keep one WebGL renderer, CPU-bounded rendering, reduced-motion behavior, resize/visibility pausing, selection and keyboard-accessible readout.
3. Improve scale/readout hierarchy and maintain the Chart.js fallback when WebGL setup/context fails.
4. Run focused scene/component tests and verify the tests added in Task 1 now pass.

### Task 3: Clarify the revenue console and group comparison grid

**Files:**
- Modify: `frontend/src/components/admin/workbench/SubAdminCommissionCalendar.vue`
- Modify: `frontend/src/components/admin/workbench/SubAdminCommissionGroupStats.vue`
- Modify: related locale entries only if labels are added or clarified.
- Test: `frontend/src/components/admin/workbench/__tests__/SubAdminCommissionCalendar.spec.ts`
- Test: `frontend/src/components/admin/workbench/__tests__/SubAdminCommissionGroupStats.spec.ts`

**Steps:**
1. Reorganize the month/metric summary so commission and actual consumption are both legible and the active chart metric is explicit.
2. Restyle the group grid as dense, scannable console panels with ranked values, alternate metric, share and mini-trend; preserve all groups and selection behavior.
3. Verify loading, empty/error states, theme changes, and group/date drill-down.

### Task 4: Verify desktop/mobile visuals and integrate into local dev

**Files:**
- Verify: affected workbench components and tests.

**Steps:**
1. Run focused frontend tests for the changed workbench components.
2. Run `pnpm typecheck` once in `frontend` per local repository policy.
3. Start/reuse the prescribed local dev stack from `/Users/alien/Documents/sub2`; verify `/admin/workbench` on desktop and mobile, both themes, and WebGL fallback if available.
4. Review the complete diff, commit this worktree change, merge it into `/Users/alien/Documents/sub2` local `dev`, then rerun focused validation against the integrated source.
