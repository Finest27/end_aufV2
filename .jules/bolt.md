## 2024-06-04 - Optimize Multiple COUNT(*) Queries in SQLite
**Learning:** Executing multiple sequential aggregate queries (e.g., `COUNT(*)`) on the same table causes redundant table scans and increases latency, particularly with larger datasets in SQLite.
**Action:** Combine multiple aggregate conditions into a single query using conditional aggregation, such as `COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)`. This ensures a single table scan and reduces database roundtrips.
