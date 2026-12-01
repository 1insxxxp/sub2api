# Single Check-in Protection Switch

**Goal:** Replace check-in mode, evidence threshold and browser requirement controls with one enable switch.

**Approved design:** On saves `checkin_mode=enforce`, `association_threshold=2`, `association_require_browser=true`. Off saves `observe` with the same fixed evidence settings; observation never withholds rewards. Existing enforce/strict values display as enabled; reading alone never rewrites configuration. Saving applies the approved single policy. Existing reviews, reward snapshots, allowlist and registration settings retain their existing APIs and behavior. No database migration or production change.

**Architecture:** Reuse the current risk API and review engine, common Toggle and neutral admin layout. Keep registration controls separate. Describe the fixed rule in both locales.

**Tech Stack:** Vue, TypeScript, Vitest; existing Go risk service unchanged.

## Implementation Plan

1. Replace obsolete configurable-threshold component tests with switch coverage: legacy mode loading, enable/disable payloads, normalization to 2/browser, registration preservation, save errors, duplicate submissions and load retry. Run the component suite and confirm failures before implementation.
2. Update `frontend/src/components/admin/checkin/CheckinRiskSettings.vue` and `frontend/src/i18n/locales/{zh,en}/admin/checkinRisk.ts`. Render one labelled accessible switch, preserve registration controls and validation, normalize check-in rules only in submitted payload.
3. Run focused component/panel/locale tests, frontend typecheck and changed-file ESLint serially after checking competing heavy processes. Review diff, commit, integrate explicit files into canonical local dev preserving unrelated work, synchronize preview and verify HTTP responses.

**Verification:** Confirm mode selector and threshold inputs are absent, switch off never submits enforcing mode, and registration fields are preserved. Existing backend default-policy regression covers same-pair, same-day reward and shared-browser semantics.
