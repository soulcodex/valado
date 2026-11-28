import type { Root, Element } from 'hast';

/** Preserve explicit section identities across translated headings. */
export function stableHeadings() {
  return (tree: Root): void => {
    const ids = new Set<string>();
    function walk(parent: Root | Element): void {
      for (const node of parent.children) {
        if (node.type !== 'element') continue;
        if (/^h[1-6]$/.test(node.tagName)) {
          const last = node.children.at(-1);
          if (last?.type === 'text') {
            const match = last.value.match(/\s+\{#([a-z][a-z0-9-]*)\}$/);
            const id = match?.[1];
            if (!id)
              throw new Error(
                'Documentation headings require a stable section ID, for example: Title {#section-id}',
              );
            if (id) {
              if (ids.has(id))
                throw new Error(`Duplicate documentation section: ${id}`);
              ids.add(id);
              node.properties['id'] = id;
              last.value = last.value.slice(0, match.index);
            }
          }
        }
        walk(node);
      }
    }
    walk(tree);
  };
}
