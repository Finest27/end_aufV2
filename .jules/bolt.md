## 2024-05-08 - Optimized Database Query
**Learning:** Found multiple count queries running in series when querying stats.
**Action:** Use conditional aggregation to combine them into one query.
## 2024-05-08 - Fixed Unpacking of sql.NullString on Frontend
**Learning:** Found that frontend JS accesses `item.rewritten_content?.String` but fails to check `.Valid` first. When unmarshaling `sql.NullString` into JSON, it serializes as `{"String": "...", "Valid": true}`. If `Valid` is false, `String` still exists as empty string or zero value, which could incorrectly display as an empty string instead of fallback content. Additionally, if the JS attempts to extract values directly, it should properly map it to avoid displaying `[object Object]` if it falls back to printing the whole structure somewhere.
**Action:** Always check `.Valid` when extracting fields that are `sql.NullString` from Go JSON responses.
