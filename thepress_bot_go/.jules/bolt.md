## 2024-05-27 - [Optimize GetStats queries]
**Learning:** Found an N+1 query pattern in SQLite database interactions where `GetStats` uses three separate `COUNT(*)` queries on the same table.
**Action:** Combine them into a single query using conditional aggregation (e.g. `COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)`) to reduce DB roundtrips and latency.
