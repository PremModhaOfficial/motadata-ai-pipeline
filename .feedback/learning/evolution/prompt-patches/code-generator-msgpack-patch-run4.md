<!-- Source: IM-003 (BLOCKER), IM-B02, CLAUDE.md architecture mandate -->
<!-- Confidence: high -->
<!-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->

## Learned Patterns

### List/Query Results — MsgPack Columnar Encoding, Not JSON
Per architecture mandate: "Column-oriented MsgPack encoding for all query results — row-based JSON for result sets is forbidden."

For ALL List/Query repository methods:
1. Scan rows into `[]map[string]any` via `scanToMapSlice()` — NOT into typed domain structs
2. Encode results using `EncodeColumnar()` (MsgPack) — NOT `json.Marshal()`
3. Return column-oriented data (column names + column arrays) not row-oriented (array of objects)

**Anti-pattern**: `rows.Scan(&incident.ID, ...); incidents = append(incidents, &incident); json.Marshal(incidents)`
**Correct pattern**: `maps := scanToMapSlice(rows); result := EncodeColumnar(maps)`

Single-entity GET operations (by ID) can use typed struct scanning and JSON. Only List/Query operations that return multiple rows must use the columnar MsgPack pattern.
