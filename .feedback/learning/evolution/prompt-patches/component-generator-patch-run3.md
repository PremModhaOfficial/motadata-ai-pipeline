<!-- Source: FCR-007 runs #2+#3, FE-retro raw HTML tables -->
<!-- Confidence: high -->
<!-- Run: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c -->

## Learned Patterns

### Library-First Table Components (MANDATORY)
When creating ANY table or data listing component:
1. FIRST: Read `lib/motadata-react-library/dist/index.d.ts` and search for `DataTable`, `Table`, `TableRow`, `TableHeader`, `TableBody`, `TableCell`
2. If library components exist: use them with library props API
3. If library components do NOT exist: create a project-level DataTable in `src/frontend/components/common/` using `<table>` with `mdt-` prefix Tailwind classes and log to `docs/frontend/missing-components-log.md`
4. NEVER use raw `<thead>/<tbody>/<tr>/<th>/<td>` without a library or project-level wrapper component

This finding (FCR-007) persisted after 2 retry attempts across 2 consecutive runs. The agent must check the library export before creating table markup.

Source: FCR-007 (component-generator raw HTML tables, runs #2 and #3)
