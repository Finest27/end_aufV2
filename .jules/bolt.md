## 2024-05-28 - Optimize SQLite GetStats Query
**Learning:** The application does three separate COUNT queries on the `articles` table to get dashboard stats (published, pending, failed) in `SQLiteArticleRepository.GetStats`. As the database grows, this results in three full table scans instead of one.
**Action:** Combined these into a single query using `COUNT(CASE WHEN ... THEN 1 END)`. This drastically reduces the database access time by requiring only a single pass over the table.
