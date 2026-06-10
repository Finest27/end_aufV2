## 2024-06-10 - [Optimize DOM Insertions (Bolt Optimization)]
**Learning:** Found an anti-pattern in Vanilla JS frontend when rendering tables in loops where `queue.forEach` was inserting elements directly into the DOM (`queueBody.appendChild(tr)`), resulting in multiple expensive layout reflows.
**Action:** Used `DocumentFragment` to batch DOM insertions (`fragment.appendChild(tr)`) before appending the entire fragment to the DOM (`queueBody.appendChild(fragment)`), minimizing layout reflows and improving performance.
