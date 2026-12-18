---
name: responsive-component
description: Builds responsive React components that adapt to their own available space using compact and roomy variants, with a default automatic behavior that callers can override. Use when creating or refactoring React components for responsiveness, container queries, ResizeObserver layout changes, style-only adaptation, structure changes, or compact layouts.
compatibility: Requires React and TypeScript. Examples use CSS Modules; any CSS solution supporting container queries works.
metadata:
  version: "1.0"
---

# responsive-component

Build React components that adapt to the **space available to them**, not the viewport. A component has a compact variant when space is tight and a roomy variant when there is enough space. It must work by default without callers passing props, and callers must be able to force a variant when needed.

## Core principles

- **Container-first, not device-first.** Do not call variants "desktop" and "mobile" and do not switch on screen width. The same component can be roomy in a wide modal on a phone and compact in a narrow sidebar on a desktop.
- **Default automatic behavior.** `isCompact` defaults to `'auto'`. In automatic mode the component observes its own available width and compares it with a breakpoint.
- **Callers can override.** `isCompact={true}` forces compact and `isCompact={false}` forces roomy regardless of width. Overrides must always win.
- **Every component owns a default breakpoint.** Define a sensible local default (the examples use `600px`). Expose a `breakpoint` prop where JavaScript measurement is involved. For pure CSS container queries, document how to override the threshold (modifier class or data attribute) because container query thresholds cannot read custom properties.
- **Pick the smallest approach that works:**
  - Only styles need to change: CSS container query on the component root.
  - DOM structure needs to change: `ref` + `ResizeObserver` + `isCompact` state.
  - Both: combine them, ideally keeping one source of truth for the compact state.

## When to use

- Creating a new React component that must look or behave differently in tight versus wide spaces.
- Refactoring "mobile/desktop" conditional rendering or viewport media queries into container-based responsiveness.
- Adding an `isCompact` automatic default with explicit overrides.
- Choosing between CSS-only styling, structure replacement, or both.

## Choosing an approach

| Need | Approach | Reference |
| ---- | -------- | --------- |
| Spacing, direction, visibility, typography change only | `@container` query on the component's own root | [style-only.md](references/style-only.md) |
| Different markup (for example table vs accordion) | `ref` + `ResizeObserver` + `isCompact` prop | [structure-change.md](references/structure-change.md) |
| Styles and markup both change | Combine CSS variant styles with measured compact state | [combined.md](references/combined.md) |
| Parent must detect size and pass a variant down | Parent ref + `ResizeObserver` passes `isCompact` | [examples.md](references/examples.md) |
| Parent owns the container and styles child internals | Parent `@container` + child structure hooks | [examples.md](references/examples.md) |

## Workflow

1. **Identify what changes.** List visual differences and structural differences separately.
2. **Choose ownership.** Prefer the component owning its own root container and measurement. Use parent-owned size detection only when the parent must coordinate multiple children or the component is purely presentational.
3. **Define the API.** Keep `isCompact?: boolean | 'auto'` with default `'auto'`; add `breakpoint?: number` when measuring in JavaScript. Define the component's default breakpoint.
4. **Implement the automatic default.** Use a CSS container query for style-only changes, or `ResizeObserver` on the component root for structure changes. Never listen to `window` resize for component responsiveness.
5. **Implement overrides.**
   - CSS: map `data-compact` to `'auto'`, `'true'`, or `'false'` and scope the automatic query to `auto` only.
   - JS: derive `compact = isCompact === 'auto' ? measuredCompact : isCompact`; skip observation while an explicit override is active.
6. **Handle edge cases.**
   - Attach the `ref` to the measured element; an unassigned ref silently breaks measurement.
   - Measure once before observing to avoid a wrong initial layout, and disconnect the observer in cleanup.
   - CSS container queries style descendants of a container, not the container element itself; put `container-type: inline-size` on the component root and style its children, or wrap it.
   - Write mobile/compact-first CSS; let the container query upgrade to roomy at `min-width`.
7. **Verify.** Resize the component's container without changing the viewport, then check: automatic compact below the breakpoint, automatic roomy above it, forced `true` stays compact at any width, forced `false` stays roomy at any width.

## Quality bar

- Automatic behavior works with no props passed.
- Explicit overrides always beat measured or queried size.
- Only one variant is rendered in the DOM; do not render both and hide one with CSS when markup differs.
- Preserve semantics and accessibility across variants: table semantics for tables, accordion buttons with `aria-expanded` for accordions, and equivalent content and focus behavior.
- Clean up observers and listeners; no leaked subscriptions.
- Avoid JavaScript when CSS container queries solve the problem.
- Keep examples and component code free of comments unless they clarify a non-obvious constraint.

## References

- [examples.md](references/examples.md) — usage for every case, parent-owned patterns, and comparison matrix.
- [style-only.md](references/style-only.md) — self-contained container query component with overrides.
- [structure-change.md](references/structure-change.md) — ResizeObserver component swapping table and accordion.
- [combined.md](references/combined.md) — structure change plus compact styling.
