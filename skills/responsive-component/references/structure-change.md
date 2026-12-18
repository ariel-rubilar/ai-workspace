# Structure-change responsiveness

Use this when the DOM structure changes between compact and roomy spaces, for example replacing a table with an accordion. CSS alone cannot change markup, so the component measures its own available width with `ResizeObserver` and selects a variant.

## Recommended pattern: component measures itself

Use the canonical [useContainerCompact](use-container-compact.md) hook. It provides content-box measurement, explicit overrides, cleanup, and a deliberate SSR/hydration initial state using `defaultCompact`.

### `ChangeStructExample.tsx`

```tsx
import { useId, useState } from 'react'
import { useContainerCompact, type CompactProp } from './useContainerCompact'

const DEFAULT_BREAKPOINT = 600

type ReportRow = {
  id: string
  name: string
  status: string
}

const rows: ReportRow[] = [
  { id: 'alpha', name: 'Alpha', status: 'Ready' },
  { id: 'beta', name: 'Beta', status: 'Pending' },
]

interface ReportsTableProps {
  rows: ReportRow[]
}

export function ReportsTable({ rows }: ReportsTableProps) {
  return (
    <table>
      <caption>Reports</caption>
      <thead>
        <tr>
          <th scope="col">Name</th>
          <th scope="col">Status</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((row) => (
          <tr key={row.id}>
            <th scope="row">{row.name}</th>
            <td>{row.status}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

interface ReportsAccordionProps {
  rows: ReportRow[]
  expandedId: string | null
  onToggle: (id: string) => void
}

export function ReportsAccordion({
  rows,
  expandedId,
  onToggle,
}: ReportsAccordionProps) {
  const baseId = useId()

  return (
    <div>
      {rows.map((row) => {
        const expanded = expandedId === row.id
        const buttonId = `${baseId}-${row.id}-button`
        const panelId = `${baseId}-${row.id}-panel`

        return (
          <div key={row.id}>
            <h3>
              <button
                id={buttonId}
                type="button"
                aria-expanded={expanded}
                aria-controls={panelId}
                onClick={() => onToggle(row.id)}
              >
                {row.name}
              </button>
            </h3>
            <div
              id={panelId}
              role="region"
              aria-labelledby={buttonId}
              hidden={!expanded}
            >
              <p>{row.status}</p>
            </div>
          </div>
        )
      })}
    </div>
  )
}

interface ChangeStructExampleProps {
  isCompact?: CompactProp
  breakpoint?: number
  defaultCompact?: boolean
}

export function ChangeStructExample({
  isCompact = 'auto',
  breakpoint = DEFAULT_BREAKPOINT,
  defaultCompact = true,
}: ChangeStructExampleProps) {
  const { ref, compact } = useContainerCompact({
    isCompact,
    breakpoint,
    defaultCompact,
  })
  const [expandedId, setExpandedId] = useState<string | null>(null)

  const toggle = (id: string) => {
    setExpandedId((current) => (current === id ? null : id))
  }

  return (
    <div ref={ref}>
      {compact ? (
        <ReportsAccordion rows={rows} expandedId={expandedId} onToggle={toggle} />
      ) : (
        <ReportsTable rows={rows} />
      )}
    </div>
  )
}
```

## Why this works

- `ref` is attached to the root whose content width represents the available space, and `useContainerCompact` binds a `ResizeObserver` to it.
- `ResizeObserver` reacts when the parent layout gives the component more or less room, including sidebar toggles, flex reflow, and modal resizing. `window` resize misses these changes.
- The hook measures before paint on the client, uses `defaultCompact` on the server/hydration, and disconnects in cleanup.
- Explicit `true` and `false` bypass measured state, so callers can force a variant.
- Compact width does not imply touch input. Keep pointer- or hover-specific behavior in pointer/hover media features, not in the compact breakpoint.

## Preserving state and focus

- The measured root stays mounted; only the table/accordion subtree swaps. `expandedId` lives above the branch so accordion state survives a resize across the breakpoint and can be shared with future table state such as selection or sorting.
- Lift any state that both variants need (selected row, sort, filters, drafts) into the component root or a parent/context above the variant switch.
- If the threshold can change while focus is inside the swapped subtree, focus disappears when the old node unmounts. Move focus to the equivalent control or defer the swap until the interaction ends.
- Keep data in one source (`rows`) and render both variants from it to prevent content drift.

## SSR and hydration

- Structure measurement requires a client component. Add `'use client'` in Next.js App Router or equivalent frameworks.
- `defaultCompact` is used on the server and during hydration; the default is compact. Pass `defaultCompact={false}` when roomy is the safer initial assumption.
- No hydration warning occurs because both server and first client render use `defaultCompact`; the hook measures after commit and updates before paint.
- Do not render both table and accordion and hide one with CSS. That duplicates interactive content, ids, and accessibility nodes.

## Usage

```tsx
<ChangeStructExample />
<ChangeStructExample breakpoint={720} />
<ChangeStructExample isCompact={true} />
<ChangeStructExample isCompact={false} />
<ChangeStructExample defaultCompact={false} />
```

## Accessibility

- Render only the active variant. Do not render both a table and an accordion and hide one.
- Tables use `caption`, `thead`, `th scope="col"`, and row headers (`th scope="row"`).
- Accordions use real buttons with `aria-expanded` and `aria-controls`; panels use a labelled region and the `hidden` attribute.
- Generate ids with `useId` so multiple instances do not collide.
- Preserve equivalent content and focus behavior across variants.

See [examples.md](examples.md) for the parent ref variant and the comparison matrix.
