## 2024-06-06 - Batching DOM Insertions in Frontend Queue Table

**Learning:** When repeatedly inserting elements into the DOM in the Vanilla JS frontend (e.g., rendering table rows in loops like `pollQueue`), directly appending elements in the loop causes costly layout reflows and browser thrashing, especially when the queue grows large.
**Action:** Use `DocumentFragment` to batch DOM insertions outside the loop and append the fragment directly to the DOM once, ensuring minimal layout reflows and improving visual rendering performance.
