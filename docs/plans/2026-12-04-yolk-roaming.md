# Yolk free roaming

**Goal:** Let the floating support mascot take occasional short and long walks and perform small, varied gestures without changing its appearance or making the chat hard to open.

**Design:** Use the inset launcher track as a normalized coordinate space. A walk travels from its current position to one destination and settles there. Only explicit drag-and-drop changes the saved position. Resting for a randomized interval can include a single short gesture, chosen without immediate repetition. Hover, focus, chat, drag, onboarding, page visibility and reduced motion take precedence. Chat avatars do not roam or get autonomous gestures.

**Implementation and verification**

1. Update `FloatingSupport.spec.ts` to test arrival, continuation, interruptions, storage and bounded random behavior rather than the former fixed round trip. Run the focused test against the old implementation.
2. Implement destination selection and cancellable idle and walking timers in `useSupportDock.ts`; use a one-way CSS translation in `FloatingSupport.vue`. Keep hints anchored to the resting mascot.
3. Implement five finite poses in `SupportYolk.vue`, independently of click feedback. Test resting, movement, interruptions and reduced motion.
4. Run support component tests, lint the changed sources, and run front-end type checking. Check rendered movement, bounds, chat and motion preferences at desktop and phone sizes.
5. Merge into local dev, verify the local frontend and backend, and leave production unchanged.
