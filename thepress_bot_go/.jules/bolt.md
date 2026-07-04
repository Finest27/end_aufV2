## 2024-05-24 - DocumentFragment for Vanilla JS Table Rendering
**Learning:** In Vanilla JS dashboards, repeatedly appending rows (`appendChild`) to a table body in a loop causes layout thrashing and reflows, which degrades performance as the list grows.
**Action:** Always batch DOM insertions using `DocumentFragment` when rendering arrays of data to minimize main thread blocking and reflows.
