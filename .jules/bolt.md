## 2024-06-03 - [DocumentFragment Optimization in pollQueue]
**Learning:** Vanilla JS rendering in loops for frequent API polling creates O(N) layout reflows per render cycle. This is particularly problematic in a dashboard queue that updates automatically.
**Action:** Always batch DOM insertions using `DocumentFragment` when rendering arrays of data in Vanilla JS applications to minimize layout thrashing and maintain 60FPS UI.
