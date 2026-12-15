/**
 * Rehype plugins for the documentation's MDX (resources/docs), run by Vite
 * (vite.config.ts). Heading ids follow the rules of the Go side (docs/docs.go),
 * which builds each page's table of contents and the search index from the
 * same headings: lowercase, each run of characters other than letters and
 * digits replaced by "-", and "-1", "-2"… on repeats.
 */

interface Node {
    type: string;
    tagName?: string;
    value?: string;
    properties?: Record<string, unknown>;
    data?: { meta?: string | null };
    children?: Node[];
}

function text(node: Node): string {
    return node.type === 'text' ? (node.value ?? '') : (node.children ?? []).map(text).join('');
}

function visit(node: Node, fn: (node: Node, parent?: Node) => void, parent?: Node) {
    fn(node, parent);
    node.children?.forEach((child) => visit(child, fn, node));
}

export function rehypeHeadingIds() {
    return (tree: Node) => {
        const seen = new Map<string, number>();
        visit(tree, (node, parent) => {
            if (parent !== tree || node.type !== 'element' || !/^h[1-6]$/.test(node.tagName ?? '')) {
                return;
            }
            const base = text(node)
                .toLowerCase()
                .split(/[^\p{L}\p{N}]+/u)
                .filter(Boolean)
                .join('-');
            const count = seen.get(base) ?? 0;
            seen.set(base, count + 1);
            node.properties = { ...node.properties, id: count > 0 ? `${base}-${count}` : base };
        });
    };
}

/** Pass a fence's title (```json title="mcp.json") to the code block. */
export function rehypeCodeTitles() {
    return (tree: Node) => {
        visit(tree, (node, parent) => {
            if (node.type !== 'element' || node.tagName !== 'code' || parent?.tagName !== 'pre') {
                return;
            }
            const title = /title="([^"]*)"/.exec(node.data?.meta ?? '')?.[1];
            if (title) {
                parent.properties = { ...parent.properties, dataTitle: title };
            }
        });
    };
}
