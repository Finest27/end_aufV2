
## 2024-06-16 - DocumentFragment for DOM insertions in Vanilla JS SPA
**Learning:** In the Vanilla JS frontend (`script.js`), repeatedly rendering `<tr>` rows directly into the `queueBody` table using `.appendChild()` within a loop causes a browser layout reflow on every single insertion. For a long list of articles, this noticeably degrades UI responsiveness and main-thread performance.
**Action:** Always utilize a `DocumentFragment` (`document.createDocumentFragment()`) to batch DOM node creations. Append the constructed rows to the fragment inside the loop, and perform a single `appendChild` to the real DOM (`queueBody`) at the very end.
