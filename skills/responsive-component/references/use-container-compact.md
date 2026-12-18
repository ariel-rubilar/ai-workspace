# Canonical `useContainerCompact` hook

Use this hook for structure changes and combined style/structure changes. It centralizes content-box measurement, automatic observation, explicit overrides, cleanup, and the SSR/hydration initial state.

### `useContainerCompact.ts`

```tsx
import { useEffect, useLayoutEffect, useRef, useState } from 'react'

export type CompactProp = boolean | 'auto'

interface UseContainerCompactOptions {
  breakpoint: number
  isCompact?: CompactProp
  defaultCompact?: boolean
}

const useIsomorphicLayoutEffect =
  typeof window === 'undefined' ? useEffect : useLayoutEffect

function getContentWidth(element: HTMLElement) {
  const style = getComputedStyle(element)
  const paddingX = parseFloat(style.paddingLeft) + parseFloat(style.paddingRight)
  return element.clientWidth - paddingX
}

export function useContainerCompact<T extends HTMLElement = HTMLDivElement>({
  breakpoint,
  isCompact = 'auto',
  defaultCompact = true,
}: UseContainerCompactOptions) {
  const ref = useRef<T>(null)
  const [measuredCompact, setMeasuredCompact] = useState(defaultCompact)

  useIsomorphicLayoutEffect(() => {
    if (isCompact !== 'auto') return

    const element = ref.current
    if (!element) return

    const update = (contentWidth: number) => {
      setMeasuredCompact(contentWidth < breakpoint)
    }

    update(getContentWidth(element))

    if (typeof ResizeObserver === 'undefined') {
      const handleResize = () => update(getContentWidth(element))
      window.addEventListener('resize', handleResize)
      return () => window.removeEventListener('resize', handleResize)
    }

    const observer = new ResizeObserver((entries) => {
      const entry = entries[0]
      if (entry) update(entry.contentRect.width)
    })
    observer.observe(element)

    return () => observer.disconnect()
  }, [breakpoint, isCompact])

  return {
    ref,
    compact: isCompact === 'auto' ? measuredCompact : isCompact,
  }
}
```

## Behavior

- **Automatic mode:** `isCompact` defaults to `'auto'`. The hook measures the root content width and compares it with `breakpoint`. `ResizeObserver` uses `entry.contentRect.width`, which is the same content box CSS container queries measure.
- **Explicit override:** when `isCompact` is `true` or `false`, the effect returns early and no observer is subscribed. The returned `compact` is the forced boolean, so overrides always win.
- **Initial measurement:** the initial width is read before subscribing, so the component does not wait for the first observer callback. `useIsomorphicLayoutEffect` runs before paint on the client to avoid a visible flash.
- **SSR/hydration:** `defaultCompact` (default `true`, compact-first) is used by `useState` on the server and during hydration. Pass `defaultCompact={false}` when roomy is the safer initial guess for your users. The server cannot know the measured width; no hydration mismatch occurs because both sides start from `defaultCompact`.
- **Cleanup:** the observer disconnects or the resize listener is removed when the component unmounts or `breakpoint`/`isCompact` changes.
- **Legacy fallback:** when `ResizeObserver` is unavailable, the hook falls back to window resize and still measures once. Modern browsers support `ResizeObserver`; the fallback is for legacy or unusual embeddings only.
- **Visible content during SSR:** server markup shows the `defaultCompact` variant until hydration. Keep visible layout stable across variants and choose the default to minimize shift.
- **Content box:** `clientWidth` excludes borders and scrollbars, then padding is subtracted, matching the CSS content box. If the root has padding or border, this prevents CSS and JS thresholds from disagreeing.
- **Client components:** in Next.js App Router, add `'use client'` to modules that use this hook. Style-only components with no hooks can remain Server Components.

## Usage

```tsx
import { useContainerCompact, type CompactProp } from './useContainerCompact'

interface CardListProps {
  isCompact?: CompactProp
  breakpoint?: number
  defaultCompact?: boolean
}

export function CardList({
  isCompact = 'auto',
  breakpoint = 600,
  defaultCompact = true,
}: CardListProps) {
  const { ref, compact } = useContainerCompact({
    isCompact,
    breakpoint,
    defaultCompact,
  })

  return (
    <div ref={ref}>
      {compact ? <CompactList /> : <CardGrid />}
    </div>
  )
}
```

## Testing notes

- Mock `ResizeObserver` in jsdom; assert `observe`, `disconnect`, and callback behavior.
- Verify that forced props skip observation and that returning to `'auto'` measures immediately.
- Test `defaultCompact` on the server and during hydration for both values.
- Test padding/border on the root against the CSS content-box threshold.
