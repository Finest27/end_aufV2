## 2024-05-10 - SQLite Dashboard Query Contention
**Learning:** The dashboard frequently polls `/api/analytics` which calls `GetStats`. Doing three separate `COUNT(*)` queries repeatedly causes lock contention on the SQLite db and slows down the frontend due to unnecessary database roundtrips.
**Action:** Use conditional aggregation (`COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)`) to combine multiple counting queries into a single query for dashboard metrics.
