# Combined style and structure responsiveness

Use this when the markup changes between compact and roomy spaces (for example table to accordion) and the surrounding styles also change (for example header direction and spacing).

## Recommended pattern: one compact state drives both

Measure the component root with `ResizeObserver`, derive a single `compact` boolean, and use it for both the structural swap and `data-compact`. The same default breakpoint and override rules apply.

### `CombinedExample.tsx`

```tsx
import { useEffect, useRef, useState } from 'react'
import styles from './CombinedExample.module.css'

type CompactProp = boolean | 'auto'

interface CombinedExampleProps {
  isCompact?: CompactProp
  breakpoint?: number
}

const DEFAULT_BREAKPOINT = 600

function Table() {
  return <table><tbody><tr><td>Some example of table</td></tr></tbody></table>
}

function Accordion() {
  return <div>Some example of accordion</div>
}

export function CombinedExample({
  isCompact = 'auto',
  breakpoint = DEFAULT_BREAKPOINT,
}: CombinedExampleProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const [measuredCompact, setMeasuredCompact] = useState(true)

  useEffect(() => {
    if (isCompact !== 'auto') return

    const element = containerRef.current
    if (!element) return

    const update = () => {
      setMeasuredCompact(element.getBoundingClientRect().width < breakpoint)
    }

    update()

    const observer = new ResizeObserver(update)
    observer.observe(element)

    return () => observer.disconnect()
  }, [breakpoint, isCompact])

  const compact = isCompact === 'auto' ? measuredCompact : isCompact

  return (
    <div
      ref={containerRef}
      className={styles.container}
      data-compact={compact ? 'true' : 'false'}
    >
      <header className={styles.header}>
        <h1>Reports</h1>
      </header>
      <div className={styles.content}>
        {compact ? <Accordion /> : <Table />}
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

## Alternative: CSS queries for styles and JS for structure

If the style changes can stay independent of the `breakpoint` prop, keep `container-type: inline-size` on the root and use a `@container` query for styles, while `ResizeObserver` swaps the structure. This avoids toggling style attributes with JavaScript but has two independent threshold definitions: the CSS query and the `breakpoint` prop. They must document the same default breakpoint, and custom per-instance breakpoints can make them diverge.

See [style-only.md](style-only.md) and [structure-change.md](structure-change.md) for the individual patterns.
