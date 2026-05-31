## 2024-05-24 - SQLite Conditional Aggregation for Dashboard Polling
**Learning:** For SQLite databases used in rapid polling environments (like the dashboard polling `GetStats`), running multiple sequential `COUNT(*)` queries with different `WHERE` clauses creates unnecessary latency and lock contention, even in WAL mode.
**Action:** Always combine multiple counting operations on the same table into a single scan using conditional aggregation: `COALESCE(SUM(CASE WHEN condition THEN 1 ELSE 0 END), 0)`. The `COALESCE` is critical to prevent `NULL` values when the table is completely empty.

## 2024-05-24 - DocumentFragment for WebSocket Data Streams
**Learning:** When vanilla JS frontends consume rapid WebSocket or polling updates (like the article queue), clearing and rebuilding large DOM structures by repeatedly appending to a parent element (e.g., `queueBody.appendChild`) triggers a layout reflow on every insertion, causing jank.
**Action:** When rendering arrays of elements in vanilla JS, always construct the nodes inside a `document.createDocumentFragment()`. Append the nodes to the fragment, and then append the fragment to the DOM exactly once to eliminate redundant reflows.
