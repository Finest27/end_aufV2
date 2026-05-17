## 2023-10-27 - SQLite Conditional Aggregation Optimization
**Learning:** SQLite cannot effectively run concurrent COUNT queries when accessing the database over SQLx (resulting in N roundtrips) and lacks some parallel execution optimizations found in larger RDBS systems for simple aggregates. Using three separate `SELECT COUNT(*) FROM articles WHERE status = ...` queries causes 3x the latency and blocking.
**Action:** Replace multiple aggregate queries on the same table with a single query using conditional aggregation: `SELECT COALESCE(SUM(CASE WHEN condition THEN 1 ELSE 0 END), 0)`.
