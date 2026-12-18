# Usage examples and approach comparison

All examples assume the component files shown in [style-only.md](style-only.md), [structure-change.md](structure-change.md), and [combined.md](combined.md), plus the canonical [use-container-compact.md](use-container-compact.md) hook.

## 1. Default automatic behavior

Call the component without props. `isCompact` defaults to `'auto'`, so it responds to its available space and switches at its default breakpoint.

```tsx
<ChangeStyleExample />
<ChangeStructExample />
<CombinedExample />
```

For measured components, `defaultCompact` (default `true`) controls the server and hydration render only:

```tsx
<ChangeStructExample />
<ChangeStructExample defaultCompact={false} />
<CombinedExample defaultCompact={false} />
```

- The default is compact-first (`true`), which matches compact-first CSS.
- Pass `false` when roomy is the safer first assumption for your users.
- After hydration, measurement replaces the initial guess; `defaultCompact` is not an override.
- Style-only components have no `defaultCompact` prop because they render `data-compact="auto"` on the server and let CSS decide.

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
- For style-only components, the breakpoint lives in generated CSS; see the limitation in [style-only.md](style-only.md).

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
- Passing prop overrides does not affect these CSS rules; the parent owns compact/roomy state for this styling.
- Keep container ownership in one place. If the child also defines its own container, name containers explicitly to avoid ambiguity, or remove one container.
- This pattern is SSR-safe and needs no JavaScript, like the style-only pattern.

## 4. Parent owns the ref and passes `isCompact`

Use this when a parent coordinates several children based on one shared container width, or when the child should stay presentational and receive a boolean variant. Reuse the canonical hook instead of writing another observer.

```tsx
import { ChangeStructExample } from './ChangeStructExample'
import { useContainerCompact } from './useContainerCompact'

interface DashboardPanelProps {
  forceCompact?: boolean
  breakpoint?: number
  defaultCompact?: boolean
}

export function DashboardPanel({
  forceCompact,
  breakpoint = 600,
  defaultCompact = true,
}: DashboardPanelProps) {
  const { ref, compact } = useContainerCompact({
    isCompact: forceCompact ?? 'auto',
    breakpoint,
    defaultCompact,
  })

  return (
    <section ref={ref}>
      <ChangeStructExample isCompact={compact} />
    </section>
  )
}
```

- The parent measures its own element and passes a resolved boolean, so the child does not run its own observer.
- `isCompact: forceCompact ?? 'auto'` lets the hook merge parent-level overrides and skip observation when forced.
- The same pattern works with `ChangeStyleExample` (`<ChangeStyleExample isCompact={compact} />`), which uses `data-compact="true"` or `"false"` and bypasses its automatic container query.
- `defaultCompact` keeps SSR/hydration consistent for the parent hook and therefore for the boolean passed down.
- If multiple children should share one size decision, this shape avoids duplicated observers.

## 5. When to use each case

| Approach | Who detects size | Needs inner structure knowledge | Per-instance override | Breakpoint override | SSR behavior | Best for |
| -------- | ---------------- | ------------------------------- | --------------------- | ------------------- | ------------- | -------- |
| Component `@container` ([style-only](style-only.md)) | CSS | No, only component author | Yes, `isCompact` prop maps to `data-compact` | Generated CSS rule per supported threshold | SSR-safe, CSS decides | Reusable style-only components |
| Component hook ([structure-change](structure-change.md)) | Component JS (`ResizeObserver`) | No, only component author | Yes, `isCompact` prop | `breakpoint` prop | `defaultCompact` initial state | DOM structure changes |
| Combined ([combined.md](combined.md)) | Component JS (`ResizeObserver`) | No, only component author | Yes, `isCompact` prop | `breakpoint` prop | `defaultCompact` initial state | Structure and styles both change |
| Parent-owned `@container` (section 3) | Parent CSS | Yes, coupled to child markup | Parent must add its own variant rules | Generated CSS rules | SSR-safe, CSS decides | Presentational child fully controlled by parent |
| Parent ref + prop (section 4) | Parent JS via canonical hook | No | Parent merges override and passes boolean | Parent hook or prop | Parent `defaultCompact` | Shared size decision across children |

## 6. SSR and hydration checklist

- Style-only components remain Server Components when they have no client behavior.
- Components using `useContainerCompact` need a client boundary (`'use client'` in Next.js App Router).
- Choose `defaultCompact` based on the most common initial viewport or the least disruptive layout; compact-first is the default.
- Keep visible initial chrome (triggers, titles, key controls) stable across variant swaps to reduce layout shift.
- Do not render both variants and hide one with CSS; duplicate DOM, ids, and focusable elements create accessibility and state problems.
- Test with `renderToString`/`hydrateRoot` or your framework's SSR test path and assert no hydration warning.

## 7. Verification matrix

| Area | Width / setup | Expected |
| ---- | ------------- | -------- |
| Automatic compact | Wrapper at `breakpoint - 1` | Compact variant; `data-compact` resolves compact |
| Automatic roomy | Wrapper at `breakpoint` and `breakpoint + 1` | Roomy variant; `data-compact="false"` for combined |
| Forced compact | Wide wrapper, `isCompact={true}` | Compact stays compact; no observer active |
| Forced roomy | Narrow wrapper, `isCompact={false}` | Roomy stays roomy |
| Content box | Root with padding/border at the threshold | CSS query and hook agree on the same switch point |
| SSR | `defaultCompact={true}` and `defaultCompact={false}` | Server HTML matches first client render; no hydration error |
| Lifecycle | Mount/unmount and change `breakpoint` | `ResizeObserver` observes once and disconnects on cleanup/re-run |
| Accessibility | Both variants | Table has caption and scoped headers; accordion has `aria-expanded`/`aria-controls`; no duplicate active DOM |

Test notes:

- Unit tests in jsdom need a `ResizeObserver` mock; assert observe/disconnect calls.
- Test container behavior by changing a wrapper's width, not the viewport.
- Storybook viewport presets only resize the viewport and do not prove container-query behavior.
- Browser tests such as Playwright should resize a wrapper around the component for true container testing.
- If you support the no-`ResizeObserver` fallback, test the window resize listener separately.

## Pitfalls

- **Viewport media queries for component responsiveness:** a wide card in a narrow sidebar still gets the viewport's roomy styles. Use container width.
- **Viewport resize hooks for structure:** `matchMedia` and window listeners miss container-only changes from flex/grid reflow and sidebar toggles. Use `ResizeObserver`.
- **Unattached refs:** `useRef` without attaching it to the root leaves the observer with no element.
- **Observers left running:** always clean up with `disconnect()` or `removeEventListener`.
- **CSS override leakage:** query only `[data-compact='auto']` in `@container` rules so forced variants win.
- **Container styling itself:** `@container` rules cannot target the container element; style descendants or add a wrapper.
- **Box-model mismatch:** CSS container queries measure content box; `getBoundingClientRect()` includes padding and border. Use `useContainerCompact` or subtract them consistently.
- **CSS custom property thresholds:** `@container (min-width: var(--bp))` is invalid; write one threshold rule per supported breakpoint.
- **State loss on swap:** unmounting table/accordion destroys local state and focus; lift state above the variant branch and handle focus.
- **Duplicate hidden variants:** do not render both structures and hide one. Render only the selected variant.
- **Input modality confusion:** compact width does not mean touch; use pointer/hover media features for input-specific behavior.
- **Too many observers:** prefer CSS container queries for repeated cards/lists when no JS state is needed.
