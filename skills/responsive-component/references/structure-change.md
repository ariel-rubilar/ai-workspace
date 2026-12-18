# Structure-change responsiveness

Use this when the DOM structure changes between compact and roomy spaces, for example replacing a table with an accordion. CSS alone cannot change markup, so the component measures its own available width with `ResizeObserver` and selects a variant.

## Recommended pattern: component measures itself

- `isCompact` defaults to `'auto'`.
- `'auto'` measures the component root and compares it with `breakpoint` (default `600px`).
- `true` forces compact and `false` forces roomy; the observer is not needed while forced.
- The observer is disconnected on cleanup.

### `ChangeStructExample.tsx`

```tsx
import { useEffect, useRef, useState } from 'react'

type CompactProp = boolean | 'auto'

interface ChangeStructExampleProps {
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

export function ChangeStructExample({
  isCompact = 'auto',
  breakpoint = DEFAULT_BREAKPOINT,
}: ChangeStructExampleProps) {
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
    <div ref={containerRef}>
      {compact ? <Accordion /> : <Table />}
    </div>
  )
}
```

## Why this works

- `containerRef` is attached to the same element whose width represents the available space.
- `ResizeObserver` reacts when the parent layout gives the component more or less room, including sidebar toggles, flex reflow, and modal resizing. `window` resize misses these changes.
- Measuring once in the effect avoids waiting for the first observer callback and reduces layout flash.
- Explicit `true` and `false` bypass measured state, so callers can force a variant.
- Cleanup disconnects the observer, preventing leaks when the component unmounts or the breakpoint changes.

## Usage

```tsx
<ChangeStructExample />
<ChangeStructExample breakpoint={720} />
<ChangeStructExample isCompact={true} />
<ChangeStructExample isCompact={false} />
```

## Accessibility

- Render only the active variant. Do not render both a table and an accordion and hide one.
- Keep table semantics when rendering a table; use real buttons and `aria-expanded` when rendering an accordion.
- Preserve equivalent content and focus order across variants.

See [examples.md](examples.md) for the parent ref variant and the comparison matrix.
