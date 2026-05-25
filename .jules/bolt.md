## 2026-05-25 - [Frontend Performance] Batched DOM Insertions with DocumentFragment
**Learning:** In the `script.js` file, DOM manipulations inside loops (like `queueBody.appendChild(tr)` within `pollQueue()`) trigger costly layout reflows on each iteration. For long lists of items, this can cause significant performance bottlenecks in Vanilla JS frontend dashboards.
**Action:** Always batch DOM insertions using `document.createDocumentFragment()`. Append individual elements to the fragment within the loop, and then perform a single `appendChild` to the live DOM after the loop completes.
