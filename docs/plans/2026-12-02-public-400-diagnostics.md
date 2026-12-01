# Public 400 diagnostics

Goal: preserve useful request diagnostics for unmatched HTTP 400 errors after privacy filtering.

Keep configured matching rules and fallback status/code. Append bounded sanitized diagnostic text to the 400 fallback message; retain the fallback alone when no diagnostic exists. HTTP, SSE, preview and user history share the classifier. Existing credential, payload, provider and address redaction remains active. Explicit mapped messages and other statuses remain unchanged.

Implementation: add failing classifier and protocol regression cases; implement the shared fallback formatting; run focused Go service/handler tests with -p 2; commit and integrate local dev; refresh the local preview backend when build resources permit. No production release.
