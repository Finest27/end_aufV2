## 2025-06-11 - Optimize GetStats query in SQLiteArticleRepository
**Learning:** Multiple separate `SELECT COUNT(*)` queries on the same table block the read/write mutex sequentially and increase latency. SQLite can evaluate multiple conditions in a single query to return all counts simultaneously.
**Action:** Combined three aggregate queries into one conditional aggregate query to minimize database load and connection locking, leveraging SQL `CASE`.
