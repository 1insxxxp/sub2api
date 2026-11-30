# Account association noise reduction

The user approved reducing duplicate/noisy associations while retaining evidence. Inspection shows pairs are already deduplicated; the explosion is caused by joining every account sharing a public/proxy IP. Existing fixtures produce 1,124,253 pairs from 1,500 shared-proxy accounts plus three existing pairs.

## First version

Use a default `relevant` scope: retain browser matches and direct invitations; IP-only matches must involve at most 10 accounts on that IP and repeated observations spanning at least 24 hours for both accounts. Suppress IP nodes before the self join, rather than generating millions of pairs then filtering. An explicit `all` scope preserves the prior 90-day view, with 30-day usage-IP retention unchanged. Scope affects display only, not enforcement or stored evidence. Keep one unordered pair per row.

Combine the two account columns into a single account-pair column with individually clickable emails. Clicking an email sets an exact focus filter, matching either side and retaining the selected scope. A clear-focus action returns to the list. Explain the scope, display pair counts (not user counts), and preserve date/reason/status filters. Retain per-reason timestamps and reward data. Do not infer transitive ownership or declare accounts fraudulent.

No historical data deletion, migration, automatic restriction, or production deployment. Verification covers public-IP fanout, repeated small-network evidence, browser/invitation retention, full scope, exact focus, pagination, filter validation, frontend controls, and locale completeness. Merge verified work into local dev per repository instructions.
