# Yolk Idle Actions Design

## Goal

Give the classic Yolk mascot more personality with occasional singing, dancing, and play, without changing its shape or interrupting user interaction.

## Design

Extend the existing ambient gesture rotation with three finite actions. Singing raises a pair of small music notes beside Yolk; dancing combines a gentle body sway with alternating arms and feet; play has Yolk toss and catch a small ball. These remain decorative, silent, and contained within the mascot footprint.

The actions use the current randomized idle scheduler and do not add another timer loop. They only run while the mascot is resting and the page is visible. Hover, keyboard focus, drag, open support panel, onboarding, and reduced-motion preference retain their current pause behavior. Each action clears back to the classic idle pose before walking resumes.

## Verification

Add focused component tests for each action's finite CSS animation and cleanup. Extend support-dock tests to confirm all gesture types remain in the random pool, interaction cancels an active gesture, and reduced motion does not schedule autonomous gestures. Run the focused Vitest suites and frontend typecheck.
