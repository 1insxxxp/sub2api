# Probe Reference Methods Implementation Plan

> Apply the executing-plans and verification-before-completion skills while carrying out this authorized implementation.

The goal is to reproduce the public GemiLens channel detection behavior and Dubias API fingerprint workflow inside the existing local probe.

The application keeps its connection panel and capability tests. Channel decisions use an independently implemented engine with requests and branches checked against the pinned public reference. Fingerprints reuse the MIT licensed Dubias components and matching reference data. Credentials and model replies remain between this application and the configured upstream.

The stack is Node.js, browser JavaScript, the existing HTTP proxy, vendored MIT Dubias modules and local detector data.

## Task 1 — Establish references and regression baseline

- Inspect the pinned GemiLens script and official Dubias source. Record source identities and relevant defaults.
- Run the standalone probe tests after checking for concurrent heavy checks.
- Build recorded-response fixtures for request sequencing, classification, partial output and cancellation.

## Task 2 — Align Gemini channel behavior

- Add an isolated channel engine and an adapter for the existing secure local proxy.
- Match native and OpenAI probes, slim/deep branches, response features, safety comparisons and final categories.
- Preserve streaming progress, cancellation, redacted packet export and the current page organization.
- Verify representative paths against the reference executed with controlled responses.

## Task 3 — Align model fingerprint behavior

- Match challenge generation, protocol request normalization, stream parsing, relaxed sample threshold and detector scoring.
- Expose supported protocol and collection options with compatible defaults.
- Include optional tokenizer and image prompt behavior if available from the licensed reference source, and verify it independently.
- Maintain DNS pinning, local-only proxy restrictions and credential redaction.

## Task 4 — Verify and integrate

- Run backend, request fixture and browser tests, including mobile, keyboard, cancellation and errors.
- Update method provenance, local usage and statistical limitations in README and third-party notices.
- Commit the changes, merge into the current local dev while preserving unrelated work, rerun relevant checks and run the integrated app locally.
- Report actual coverage and any remaining differences. Do not push or deploy production.

## Verification record

- Standalone test suite passed 152 tests, including recorded reference workflows, parser and verdict comparisons, fingerprint collection and secure transport.
- Channel browser regression passed 12 scenarios. Fingerprint browser regression passed 10 scenarios, including early ranking while tokenizer collection continues.
- Repository UI contract checks passed 27 tests using the main worktree's existing TypeScript dependency through NODE_PATH.
- Additional development comparison covered 10,000 generated packet states without differences in the selected core verdict and anomaly fields. The committed packet fixtures preserve 270 representative states.
- Browser checks covered desktop and 390px mobile, cancellation, request locking, immediate errors, safe rendering, redacted export and existing capability tests.
- These checks replay synthetic responses. No paid upstream request or user API key was used.
- Main dev integration and local runtime health are verified during handoff. Production publishing remains outside this task.
