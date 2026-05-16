## 2025-03-09 - [SQLite Performance] Combine aggregate queries
**Learning:** The GetStats method in the SQLite repository performs three separate aggregate queries (COUNT(*)) which causes overhead. As per Bolt's guidelines and the memory instructions, these should be combined into a single query using conditional aggregation (e.g., COALESCE(SUM(CASE WHEN status = 'published' THEN 1 ELSE 0 END), 0)).
**Action:** I will update GetStats to use conditional aggregation.
