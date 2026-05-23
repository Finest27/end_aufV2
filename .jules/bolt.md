## 2024-05-23 - Optimizing multiple COUNT queries in SQLite
**Learning:** Found that `GetStats` in `SQLiteArticleRepository` executes three separate aggregate `COUNT(*)` queries. This leads to unnecessary query overhead, especially considering `RWMutex` locking mechanisms and potential SQLite connection pooling contention. In-memory `memory` context mentions conditional aggregation.
**Action:** Consolidating three `COUNT` queries into one using conditional aggregation to minimize db roundtrips and lower query latency.
