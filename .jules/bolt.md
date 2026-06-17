## 2026-06-17 - [DocumentFragment Optimization in Vanilla JS Rendering]
**Learning:** In Vanilla JS SPAs that append elements within loops (like `pollQueue` appending `<tr>`), repeatedly appending directly to the live DOM causes performance bottlenecks by triggering multiple layout reflows per iteration.
**Action:** Use `document.createDocumentFragment()` to accumulate DOM nodes in memory during the loop, and then perform a single `appendChild` to the live DOM at the end. This reduces DOM updates from O(N) to O(1).
