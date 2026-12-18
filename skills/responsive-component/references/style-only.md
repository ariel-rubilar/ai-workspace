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
- Container queries measure the root's **content box**. If you later combine this mode with JavaScript measurement, subtract padding/border or use `useContainerCompact`, which measures the content box.
- This approach is SSR-safe and needs no client hook. On the server, `data-compact="auto"` is emitted and CSS applies once styles are available; forced values render immediately.
- Browsers without container query support keep the compact-first base styles, which is a graceful fallback.

## Breakpoint override limitation

`@container change-style (min-width: 600px)` cannot accept an arbitrary per-instance threshold. CSS custom properties are not valid in size query conditions, and changing a data attribute does not rewrite a rule's threshold.

If you need a small set of alternative thresholds, write one rule per supported threshold and select the variant with a data value:

```css
@container change-style (min-width: 600px) {
  .container[data-compact='auto']:not([data-size='wide']) .header {
    flex-direction: row;
    gap: 20px;
  }
}

@container change-style (min-width: 720px) {
  .container[data-compact='auto'][data-size='wide'] .header {
    flex-direction: row;
    gap: 20px;
  }
}
```

If each instance needs an arbitrary `breakpoint` prop, use the measured approach in [use-container-compact.md](use-container-compact.md) and drive styles with `data-compact`.

## Usage

```tsx
<ChangeStyleExample />
<ChangeStyleExample isCompact={true} />
<ChangeStyleExample isCompact={false} />
```

See [examples.md](examples.md) for parent-owned container queries and the parent ref approach.
