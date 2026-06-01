## 2025-06-01 - [Optimize GetStats]
**Learning:** Avoid running multiple `COUNT(*)` queries on the same table, especially when dealing with SQLite where round-trips and locks affect performance. The repository was doing 3 queries to get stats for `published`, `pending`, and `failed` articles.
**Action:** Combined these into a single database query using conditional aggregation `COALESCE(SUM(CASE WHEN status = ... THEN 1 ELSE 0 END), 0)`. This pattern should be applied wherever multiple aggregate queries are used on the same table.
