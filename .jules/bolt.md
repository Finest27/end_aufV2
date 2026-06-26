## 2026-06-26 - [Frontend to Backend Data Mapping Issue with sql.NullString]
**Learning:** In the Go backend, when a database column uses `sql.NullString` and is mapped to an API struct, it gets serialized as an object with `{"String": "...", "Valid": true}`. In Vanilla JS frontends, directly accessing this property stringifies as `[object Object]`.
**Action:** Always ensure that when mapping `sql.NullString` fields, the frontend parses them using a helper (e.g. `getNullStr`) to extract the valid string and prevent UI artifact bugs like `[object Object]` from appearing.

## 2026-06-26 - [SQLite Aggregate Queries Returning Multiple NULL Errors]
**Learning:** Using multiple individual aggregate queries on the same table, e.g. `SELECT COUNT(*) FROM articles WHERE status = 'published'`, leads to performance overhead and potential empty set SQL errors depending on `sqlx` mapping if the table is completely empty.
**Action:** Combine them into a single query using conditional aggregation such as `COALESCE(SUM(CASE WHEN ... THEN 1 ELSE 0 END), 0)` which reduces latency and properly defaults to numeric 0 instead of returning empty sets or `NULL`.
