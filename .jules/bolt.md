## 2026-05-20 - SQLite Aggregate Queries
**Learning:** SQLite database interaction via sqlx blocks significantly on multiple successive `COUNT(*)` queries on the same table.
**Action:** When calculating statistics across different statuses, use a single conditional aggregation query with `COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)` rather than separate `SELECT COUNT(*)` statements. This ensures only a single table scan occurs.
