# Usage examples and approach comparison

All examples assume the component files shown in [style-only.md](style-only.md), [structure-change.md](structure-change.md), and [combined.md](combined.md).

## 1. Default automatic behavior

Call the component without props. `isCompact` defaults to `'auto'`, so it measures its available space and switches at its default breakpoint.

```tsx
<ChangeStyleExample />
<ChangeStructExample />
<CombinedExample />
```

## 2. Explicit overrides

Force a variant when the caller knows better than the available width.

```tsx
<ChangeStyleExample isCompact={true} />
<ChangeStyleExample isCompact={false} />
<ChangeStructExample isCompact={true} />
<ChangeStructExample isCompact={false} breakpoint={720} />
<CombinedExample isCompact={false} breakpoint={720} />
```

- `true` forces compact even in a wide container.
- `false` forces roomy even in a narrow container.
- `breakpoint` only applies when the component is in `'auto'` mode.
- For style-only components, the breakpoint lives in CSS; see the limitation in [style-only.md](style-only.md).

## 3. Parent owns `@container` and restyles child internals

Use this when the parent must control the layout of a presentational child and accepts coupling to the child's internal structure. The child exposes stable `data-part` hooks instead of leaking CSS Module class names.

```tsx
export function SummaryCard() {
  return (
    <article data-component="summary-card">
      <div data-part="header">
        <h2>Summary</h2>
      </div>
      <div data-part="content">
        <p>Some content</p>
      </div>
    </article>
  )
}
```

```tsx
import { SummaryCard } from './SummaryCard'
import styles from './Parent.module.css'

export function Parent() {
  return (
    <section className={styles.panel}>
      <SummaryCard />
    </section>
  )
}
```

```css
.panel {
  container-type: inline-size;
  container-name: summary;
}

@container summary (min-width: 600px) {
  .panel [data-part='header'] {
    display: flex;
    flex-direction: row;
    gap: 20px;
  }
}
```

Why this is usually discouraged as a default:

- The parent must know the child's internal markup (`data-part="header"`). Renaming internals breaks the parent styles.
- There is no `isCompact` override unless the parent adds its own class or data attribute and matching CSS.
- Keep container ownership in one place. If the child also defines its own container, name containers explicitly to avoid ambiguity, or remove one container.

## 4. Parent owns the ref and passes `isCompact`

Use this when a parent coordinates several children based on one shared container width, or when the child should stay presentational and receive a boolean variant.

```tsx
import { useEffect, useRef, useState } from 'react'
import { ChangeStructExample } from './ChangeStructExample'

function useContainerCompact(breakpoint = 600) {
  const ref = useRef<HTMLDivElement>(null)
  const [isCompact, setIsCompact] = useState(true)

  useEffect(() => {
    const element = ref.current
    if (!element) return

    const update = () => {
      setIsCompact(element.getBoundingClientRect().width < breakpoint)
    }

    update()

    const observer = new ResizeObserver(update)
    observer.observe(element)

    return () => observer.disconnect()
  }, [breakpoint])

  return { ref, isCompact }
}

interface DashboardPanelProps {
  forceCompact?: boolean
}

export function DashboardPanel({ forceCompact }: DashboardPanelProps) {
  const { ref, isCompact } = useContainerCompact(600)
  const compact = forceCompact ?? isCompact

  return (
    <section ref={ref}>
      <ChangeStructExample isCompact={compact} />
    </section>
  )
}
```

- The parent measures its own element and passes a resolved boolean, so the child does not run its own observer.
- Merge parent-level overrides before passing the prop: `forceCompact ?? isCompact`.
- The same pattern works with `ChangeStyleExample` (`<ChangeStyleExample isCompact={compact} />`), which then uses `data-compact="true"` or `"false"` and bypasses its automatic container query.

## 5. When to use each case

| Approach | Who detects size | Needs inner structure knowledge | Per-instance override | Breakpoint override | Best for |
| -------- | ---------------- | ------------------------------- | --------------------- | ------------------- | -------- |
| Component `@container` ([style-only](style-only.md)) | CSS | No, only component author | Yes, `isCompact` prop maps to `data-compact` | Modifier class or data value in CSS | Reusable style-only components |
| Component `ResizeObserver` ([structure-change](structure-change.md)) | Component | No, only component author | Yes, `isCompact` prop | `breakpoint` prop | DOM structure changes |
| Combined ([combined.md](combined.md)) | Component | No, only component author | Yes, `isCompact` prop | `breakpoint` prop | Structure and styles both change |
| Parent-owned `@container` (section 3) | Parent CSS | Yes, coupled to child markup | Parent must add its own variant rules | Parent CSS variant | Presentational child fully controlled by parent |
| Parent ref + prop (section 4) | Parent JS | No | Parent merges override and passes boolean | Parent hook or prop | Shared size decision across children |

## Pitfalls

- **Viewport media queries for component responsiveness:** a wide card in a narrow sidebar still gets the viewport's roomy styles. Use container width.
- **`window` resize listeners:** they miss container-only changes from flex/grid reflow, sidebar toggles, and modal resizing. Use `ResizeObserver`.
- **Unattached refs:** `useRef` without `ref={containerRef}` leaves the observer with no element.
- **Observers left running:** always call `observer.disconnect()` in the effect cleanup.
- **CSS override leakage:** query only `[data-compact='auto']` in `@container` rules so forced variants win.
- **Container styling itself:** `@container` rules cannot target the container element; style descendants or add a wrapper.
- **Duplicate hidden variants:** do not render table and accordion together and hide one. Render only the selected variant.
