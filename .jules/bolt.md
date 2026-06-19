## 2026-06-19 - [DocumentFragment for DOM Rendering]
**Learning:** In Vanilla JS frontends that render arrays into tables (like the data queue), repeatedly calling `appendChild` on the live DOM inside a loop triggers costly layout reflows and repaints for each iteration.
**Action:** Always batch DOM insertions by appending elements to a `DocumentFragment` first, then appending the fragment to the live DOM once. This reduces layout reflows to a single operation.
