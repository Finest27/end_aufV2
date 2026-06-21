## 2025-02-23 - SQLite Conditional Aggregation
**Learning:** Performing multiple `COUNT(*)` aggregate queries sequentially on the same SQLite table drastically reduces performance due to repeated table scans and lock acquisitions.
**Action:** Always combine multiple aggregates into a single SQL query using conditional aggregation (e.g., `COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)`) to ensure a single pass over the table.
