## 2026-06-07 - Conditional aggregation in SQLite for GetStats
**Learning:** SQLite cannot efficiently execute multiple independent `COUNT(*)` queries when fetching stats in one go. Using multiple `db.GetContext` calls sequentially increases latency and opens a window for state drift between queries.
**Action:** Use conditional aggregation (`COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)`) to combine multiple counting operations into a single query pass.
