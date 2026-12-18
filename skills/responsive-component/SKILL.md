---
name: responsive-component
description: Builds responsive React components that adapt to their own available space using compact and roomy variants, with a default automatic behavior, explicit overrides, and SSR-safe defaults. Use when creating or refactoring React components for responsiveness, container queries, ResizeObserver layout changes, style-only adaptation, structure changes, compact layouts, or responsive component testing.
compatibility: Requires React and TypeScript. Style-only examples use CSS container queries; ResizeObserver is required for runtime measurement (fallback included). Hooks require a client component in React Server Components setups.
metadata:
  version: "1.1"
---

# responsive-component

Build React components that adapt to the **space available to them**, not the viewport. A component has a compact variant when space is tight and a roomy variant when there is enough space. It must work by default without callers passing props, callers must be able to force a variant, and the initial server/hydration render must be deliberate.

## Core principles

- **Container-first, not device-first.** Do not call variants "desktop" and "mobile" and do not switch on screen width. The same component can be roomy in a wide modal on a phone and compact in a narrow sidebar on a desktop.
- **Default automatic behavior.** `isCompact` defaults to `'auto'`. In automatic mode the component observes its own available width and compares it with a breakpoint.
- **Callers can override.** `isCompact={true}` forces compact and `isCompact={false}` forces roomy regardless of width. Overrides must always win.
- **Every component owns a default breakpoint.** Define a sensible local default (the examples use `600px`). Expose `breakpoint` to override where JavaScript measurement is involved. For pure CSS container queries, document how to override the threshold (modifier class or data attribute) because container query thresholds cannot read custom properties.
- **Pick the smallest approach that works:**
  - Only styles need to change: CSS container query on the component root.
  - DOM structure needs to change: `ref` + `ResizeObserver` + `isCompact` state.
  - Both: combine them, keeping one source of truth for the compact state.
- **Measure the content box.** CSS size container queries measure the container's content box. JavaScript measurement must use the same box (padding and border excluded) or auto behavior and overrides can disagree near the threshold.
- **Do not confuse compact width with input modality.** A narrow container can still be used with a mouse, and a wide container can be used with touch. Use pointer/hover media features when behavior depends on input, not width.

## When to use

- Creating a new React component that must look or behave differently in tight versus wide spaces.
- Refactoring "mobile/desktop" conditional rendering or viewport media queries into container-based responsiveness.
- Adding an `isCompact` automatic default with explicit overrides.
- Choosing between CSS-only styling, structure replacement, or both.
- Making a responsive component safe for SSR, hydration, and tests.

## Choosing an approach

| Need | Approach | Reference |
| ---- | -------- | --------- |
| Spacing, direction, visibility, typography change only | `@container` query on the component's own root | [style-only.md](references/style-only.md) |
| Different markup (for example table vs accordion) | `ref` + `ResizeObserver` + `isCompact` prop | [structure-change.md](references/structure-change.md) |
| Styles and markup both change | Combine CSS variant styles with measured compact state | [combined.md](references/combined.md) |
| Parent must detect size and pass a variant down | Parent hook + passes boolean `isCompact` | [examples.md](references/examples.md) |
| Parent owns the container and styles child internals | Parent `@container` + child structure hooks | [examples.md](references/examples.md) |
| Reusable measurement hook | `useContainerCompact` | [use-container-compact.md](references/use-container-compact.md) |


## Workflow

1. **Identify what changes.** List visual differences and structural differences separately.
2. **Choose ownership.** Prefer the component owning its own root container and measurement. Use parent-owned size detection only when the parent must coordinate multiple children or the component is purely presentational.
3. **Define the API.**
   - `isCompact?: boolean | 'auto'`, default `'auto'`.
   - `breakpoint?: number`, when JavaScript measurement is used; the component defines its own default.
   - `defaultCompact?: boolean`, default `true`, for the server/hydration state of measured components.
   - Pure CSS components document how a modifier class or data value selects an alternate generated threshold.
4. **Implement the automatic default.**
   - Style-only: add `container-type: inline-size` to the root and write mobile/compact-first CSS upgraded by `@container ... (min-width: ...)`.
   - Structure: use [useContainerCompact](references/use-container-compact.md), attach its `ref` to the root, and render one variant.
   - Never listen to `window` resize for component responsiveness; use `ResizeObserver` with a window fallback only when `ResizeObserver` is unavailable.
5. **Implement overrides.**
   - CSS: map `data-compact` to `'auto'`, `'true'`, or `'false'` and scope the automatic query to `auto` only.
   - JS: `compact = isCompact === 'auto' ? measuredCompact : isCompact`; skip observation while an explicit override is active.
6. **Preserve state and focus across structure swaps.**
   - Lift selection, expanded rows, sorting, filters, and draft input above the variant boundary so they survive a swap.
   - Keep the measured root stable; only the variant subtree changes.
   - If focus can be inside the swapped subtree when the threshold is crossed, move focus to the equivalent control or defer the swap until the interaction ends.
7. **Handle edge cases.**
   - Attach the `ref` to the measured element; an unassigned ref silently breaks measurement.
   - Measure initially before observing, match the content box, and disconnect the observer in cleanup.
   - CSS container queries style descendants of a container, not the container element itself; put `container-type: inline-size` on the component root and style its children, or wrap it.
   - Write compact-first CSS; let the container query upgrade to roomy at `min-width`.
   - Prefer CSS container queries for repeated cards and lists; a `ResizeObserver` per instance has a runtime cost.
   - If browsers without container queries are a concern, compact-first defaults act as the fallback; otherwise document `@supports` behavior.
   - Use logical properties where possible and test RTL text direction; `container-type: inline-size` follows the inline axis.
8. **Verify.** See the testing matrix below.

## SSR, hydration, and Server Components

- **Style-only CSS is SSR-safe.** A component that only adds `container-type`, `@container` rules, and `data-compact` needs no measurement hook and can remain a Server Component when it has no client behavior.
- **Measured components are client components.** In Next.js App Router and similar frameworks, add `'use client'` to components or hooks that use effects, refs, or `ResizeObserver`.
- **Never read `window` or `ResizeObserver` during render.** Measure only inside an effect.
- **Use the canonical hook.** `useContainerCompact` measures before paint on the client with an isomorphic `useLayoutEffect` and uses `defaultCompact` on the server and during hydration. The default is `true` (compact-first); pass `defaultCompact={false}` when roomy is the better guess for your primary users.
- **Server HTML still uses `defaultCompact` until hydration.** Keep the most visible content (trigger, title, primary controls) stable across variants and set `defaultCompact` to minimize layout shift. Do not expect the server to know container width.
- **Do not render both variants and hide one with CSS.** It duplicates DOM, ids, form controls, and accessibility nodes, and both trees can interact with state. Only consider a CSS-hidden dual tree as a deliberate SSR-only exception for simple, non-interactive markup.

## Testing and verification

| Check | How |
| ----- | --- |
| Automatic threshold | Render the component inside fixed-width wrappers at `breakpoint - 1`, `breakpoint`, and `breakpoint + 1`; assert compact below and roomy at/above. Resize the wrapper, not the viewport. |
| Forced overrides | At narrow and wide widths, assert `isCompact={true}` stays compact and `isCompact={false}` stays roomy. |
| Measurement box | Add padding/border to the root and verify the threshold matches the CSS content-box query across CSS and JS modes. |
| Observer lifecycle | Unit-test the hook with a mocked `ResizeObserver`: observe on mount with `auto`, disconnect on unmount, reconnect on `breakpoint` change, and do not observe while forced. |
| SSR and hydration | Render on the server and hydrate; assert no hydration mismatch when `defaultCompact` matches the initial mark. Test both `defaultCompact` values. |
| Accessibility | Verify one active variant only, valid table semantics, button-based accordion with `aria-expanded`/`aria-controls`, content parity, and usable focus after a swap. |
| CSS query behavior | Use a real browser test (for example Playwright) with a resizable wrapper; Storybook viewport presets only change the viewport and do not test container queries. |
| Environment | jsdom lacks `ResizeObserver`, so mock it in unit tests; assert the legacy window-resize fallback separately if supported. |

## Quality bar

- Automatic behavior works with no props passed.
- Explicit overrides always beat measured or queried size.
- Every component has a documented default breakpoint.
- CSS and JS measurement use the same content box and threshold source.
- Only one variant is rendered in the DOM when markup differs; no duplicate accessibility nodes.
- Structure swaps preserve shared state and handle focus.
- Server rendering uses a deliberate `defaultCompact`; no hydration warnings.
- Preserve semantics and accessibility across variants: table semantics for tables, real buttons with `aria-expanded` for accordions, equivalent content and focus behavior.
- Clean up observers and listeners; no leaked subscriptions.
- Avoid JavaScript when CSS container queries solve the problem.
- Examples and component code are free of comments unless they clarify a non-obvious constraint.

## References

- [use-container-compact.md](references/use-container-compact.md) — canonical `useContainerCompact` hook with content-box measurement, SSR default, cleanup, and fallback.
- [examples.md](references/examples.md) — usage for every case, parent-owned patterns, comparison matrix, and test matrix.
- [style-only.md](references/style-only.md) — self-contained container query component with overrides and breakpoint override limits.
- [structure-change.md](references/structure-change.md) — ResizeObserver component swapping accessible table and accordion with preserved state.
- [combined.md](references/combined.md) — structure change plus compact styling from one resolved state.
