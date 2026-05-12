## 2024-05-12 - DOM Reflow Optimization in Queue Rendering
**Learning:** Appending elements one by one directly to `queueBody.appendChild(tr)` inside the `queue.forEach` loop triggers consecutive and expensive layout reflows on the dashboard, creating a bottleneck as the backend queue data grows.
**Action:** Use a `DocumentFragment` to batch loop insertions into memory first, and attach the fragment to the DOM in a single operation. This ensures continuous 60fps rendering regardless of queue size.
