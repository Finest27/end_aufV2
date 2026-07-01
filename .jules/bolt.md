## 2026-07-01 - [Optimize multiple COUNT(*) queries on the same table with conditional aggregation]
**Learning:** Doing multiple `COUNT(*)` aggregations with different `WHERE` clauses over the same SQLite table is a performance anti-pattern. Each `COUNT(*)` query forces the database to scan the table (or its indices) separately.
**Action:** Use a single query with conditional aggregation (`COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)`) to combine multiple counts into a single table scan. This reduces database I/O, latency, and context switching.
