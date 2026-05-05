## 2025-02-27 - [Sqlite N+1 Query Aggregation]
**Learning:** SQLite performance can be bottlenecked by consecutive aggregation queries (e.g., multiple `COUNT(*)` checks for different statuses).
**Action:** Always combine multi-status checks into a single query using conditional aggregation `COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)` to reduce SQLite roundtrip latency in the codebase architecture.
