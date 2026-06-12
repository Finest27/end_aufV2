## 2024-06-12 - DOM Reflow Optimization
**Learning:** Sequential `appendChild` operations inside a frontend loop (e.g., rendering table rows in `pollQueue()`) cause numerous layout reflows, degrading rendering performance when processing large queues. Batching these insertions using `DocumentFragment` limits reflows to a single operation.
**Action:** Always employ `DocumentFragment` or similar batching mechanisms when looping through arrays to generate and insert DOM elements dynamically.

## 2024-06-12 - Conditional Aggregation
**Learning:** Making multiple separate aggregate database queries (like sequential `COUNT(*)` checks for different `status` values) incurs significant latency from multiple DB round-trips. SQLite cannot efficiently use separate indices for these concurrently.
**Action:** Combine multiple aggregate requirements into a single query using conditional aggregation (`SUM(CASE WHEN...)`). This fetches all necessary statistics in one scan, optimizing performance.
