
## 2024-06-22 - Vanilla JS DOM Append Reflow Bottleneck
**Learning:** Appending DOM nodes (`appendChild`) directly to the live DOM inside a loop (like `pollQueue` rendering) triggers O(n) synchronous layout calculations and repaints in the browser. In complex dashboards like the Auto-Journalist Pro queue, this causes severe UI jank as the item count grows.
**Action:** Always batch DOM insertions in vanilla JS by appending elements to a `DocumentFragment` inside the loop, and then appending the single fragment to the live DOM exactly once. This reduces repaints to O(1).
