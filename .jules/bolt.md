## 2024-05-14 - SQLite Count Optimization
**Learning:** For SQLite database interactions using SQLX in this application, executing multiple aggregate queries (e.g., `COUNT(*)`) on the same table separately leads to performance penalties.
**Action:** Combined them into a single query using conditional aggregation (`COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)`) to reduce latency and prevent NULL returns when the table is empty.
