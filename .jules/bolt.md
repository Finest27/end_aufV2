## 2024-05-23 - SQLite Conditional Aggregation for Analytics
**Learning:** Executing multiple aggregate queries (e.g., `COUNT(*)`) separately on a single table in SQLite forces multiple table scans and prolongs the read lock duration.
**Action:** When querying multiple status counts, always use conditional aggregation (e.g., `COALESCE(SUM(CASE WHEN condition THEN 1 ELSE 0 END), 0)`) in a single query to reduce database contention and latency.
