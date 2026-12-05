# Yolk idle actions implementation plan

**Goal:** Add three occasional silent performances to the classic support launcher.

**Architecture:** Keep the existing rest timer, interaction guards and non-repeating selection in `useSupportDock.ts`. Animate only decorative children in `SupportYolk.vue`, using finite scoped CSS keyframes that settle within the existing 2400ms gesture window.

**Stack:** Vue, TypeScript, CSS, Vitest.

1. Cover singing, dancing, ball play, hover cancellation and reduced motion in `frontend/src/components/support/__tests__/{FloatingSupport,SupportYolkAmbient}.spec.ts`. Confirm that missing gestures fail.
2. Extend the gesture pool and share its type with the mascot. Draw two drifting notes, alternate the hands and feet, and toss a small ball between the hands. Keep props invisible outside their action.
3. Run the support tests and frontend typecheck. Integrate the verified commit into local dev and verify the local preview. No push or deployment.
