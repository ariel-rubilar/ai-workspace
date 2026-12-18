# Combined style and structure responsiveness

Use this when the markup changes between compact and roomy spaces (for example table to accordion) and the surrounding styles also change (for example header direction and spacing).

## Recommended pattern: one compact state drives both

Use [useContainerCompact](use-container-compact.md) to resolve automatic measurement and overrides into one boolean, then use that boolean for both the structural swap and `data-compact`. The same default breakpoint and override rules apply.

For brevity, this example reuses the exported `ReportsTable` and `ReportsAccordion` components from [structure-change.md](structure-change.md) (`ChangeStructExample.tsx`).

### `CombinedExample.tsx`

```tsx
import { useState } from 'react'
import { ReportsAccordion, ReportsTable } from './ChangeStructExample'
import { useContainerCompact, type CompactProp } from './useContainerCompact'
import styles from './CombinedExample.module.css'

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

interface CombinedExampleProps {
  isCompact?: CompactProp
  breakpoint?: number
  defaultCompact?: boolean
}

export function CombinedExample({
  isCompact = 'auto',
  breakpoint = DEFAULT_BREAKPOINT,
  defaultCompact = true,
}: CombinedExampleProps) {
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
    <div
      ref={ref}
      className={styles.container}
      data-compact={compact ? 'true' : 'false'}
    >
      <header className={styles.header}>
        <h1>Reports</h1>
      </header>
      <div className={styles.content}>
        {compact ? (
          <ReportsAccordion rows={rows} expandedId={expandedId} onToggle={toggle} />
        ) : (
          <ReportsTable rows={rows} />
        )}
      </div>
    </div>
  )
}
```

### `CombinedExample.module.css`

```css
.container .header {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.container[data-compact='false'] .header {
  flex-direction: row;
  align-items: center;
  gap: 20px;
}
```

## Why this works

- A single `compact` state drives both DOM structure and styles, so the breakpoint cannot drift between CSS and JavaScript.
- `data-compact` reflects the resolved state, including forced `true` or `false` overrides.
- The component root is measured and styled, but no container query is needed because JavaScript already resolved the state. This also allows a per-instance `breakpoint` prop.
- `expandedId` stays above the variant branch, so expanded rows survive a breakpoint crossing.
- SSR safety comes from `defaultCompact`; the first client render matches the server and then measures before paint.

## Alternative: CSS queries for styles and JS for structure

If the style changes can stay independent of the `breakpoint` prop, keep `container-type: inline-size` on the root and use a `@container` query for styles, while `ResizeObserver` swaps the structure. This avoids toggling style attributes with JavaScript but has two independent threshold definitions: the CSS query and the `breakpoint` prop. They must use the same breakpoint value, and custom per-instance breakpoints can make them diverge.

Do not mix box models: CSS queries use the content box, and `useContainerCompact` also measures the content box. If custom measurement reads `getBoundingClientRect()` without subtracting padding/border, the two modes can switch at different widths.

See [style-only.md](style-only.md) and [structure-change.md](structure-change.md) for the individual patterns.
