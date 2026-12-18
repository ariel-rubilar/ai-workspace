# Style-only responsiveness

Use this when only visual styles change between compact and roomy spaces: direction, spacing, typography, ordering, or visibility. No JavaScript or DOM swap is needed.

## Recommended pattern: component owns its container

The component root becomes a size container. Descendants respond to that container, not the viewport. `isCompact` defaults to `'auto'`; explicit `true` or `false` overrides the query.

### `ChangeStyleExample.tsx`

```tsx
import styles from './ChangeStyleExample.module.css'

type CompactProp = boolean | 'auto'

interface ChangeStyleExampleProps {
  isCompact?: CompactProp
}

export function ChangeStyleExample({ isCompact = 'auto' }: ChangeStyleExampleProps) {
  return (
    <div
      className={styles.container}
      data-compact={isCompact === 'auto' ? 'auto' : String(isCompact)}
    >
      <div className={styles.header}>
        <h1>Some title</h1>
      </div>
      <div className={styles.content}>
        <p>
          Lorem ipsum dolor sit amet consectetur adipisicing elit. Excepturi rem
          voluptatem dolore. Minus perferendis maiores commodi at doloremque
          excepturi facere aut modi exercitationem.
        </p>
        <p>
          Lorem ipsum dolor sit amet consectetur adipisicing elit. Excepturi rem
          voluptatem dolore. Minus perferendis maiores commodi at doloremque
          excepturi facere aut modi exercitationem.
        </p>
      </div>
    </div>
  )
}
```

### `ChangeStyleExample.module.css`

```css
.container {
  container-type: inline-size;
  container-name: change-style;
}

.container .header {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.container[data-compact='true'] .header {
  flex-direction: column;
  gap: 10px;
}

.container[data-compact='false'] .header {
  flex-direction: row;
  gap: 20px;
}

@container change-style (min-width: 600px) {
  .container[data-compact='auto'] .header {
    flex-direction: row;
    gap: 20px;
  }
}
```

## Why this works

- Compact-first defaults apply to every mode. Automatic mode upgrades only inside `@container change-style (min-width: 600px)`.
- The container query rule matches only when `data-compact="auto"`. Forced `true` and forced `false` never match it, so overrides always win.
- `container-type: inline-size` is on the root, and the query styles its descendant `.header`. A container query cannot style the container itself.
- The root needs a width from its parent (block layout, explicit width, or flex/grid sizing). Avoid intrinsic `width: max-content` if the component must react to shrinking.

## Breakpoint override limitation

`@container (min-width: 600px)` cannot use CSS custom properties as the threshold. Per-instance breakpoint overrides in pure CSS require another variant class or data value, for example:

```css
.container[data-breakpoint='wide'] .header {
  display: flex;
}
```

If each instance must accept an arbitrary `breakpoint` prop, use the measured `isCompact` approach in [structure-change.md](structure-change.md) and drive styles with `data-compact`.

## Usage

```tsx
<ChangeStyleExample />
<ChangeStyleExample isCompact={true} />
<ChangeStyleExample isCompact={false} />
```

See [examples.md](examples.md) for parent-owned container queries and the parent ref approach.
