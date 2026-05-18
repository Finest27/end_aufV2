## 2024-05-18 - SQLite Conditional Aggregation for Latency Reduction
**Learning:** Using separate `SELECT COUNT(*)` queries on the same table for different statuses introduces unnecessary DB locks and latency. SQLite cannot efficiently use separate indices for both filtering and sorting concurrently in a highly active table.
**Action:** Always combine multiple aggregate queries on the same table into a single query using conditional aggregation (`COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)`). This prevents returning `NULL` when the table is empty and reduces locking duration.

## 2024-05-18 - Batching DOM Insertions in Vanilla JS
**Learning:** Repeatedly appending elements directly to the DOM in a loop (e.g., rendering table rows for the queue) causes excessive layout reflows and repaints, which is a significant bottleneck in Vanilla JS.
**Action:** When inserting multiple elements, always use a `DocumentFragment` to batch the insertions in memory first, then append the fragment to the DOM in a single operation.
