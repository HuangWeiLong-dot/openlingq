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

/** Stands in for the site's address while highlighting: the page puts the real one back. */
export const ORIGIN_PLACEHOLDER = '__OLQ_ORIGIN__';
const ORIGIN_TOKEN = 'https://openlingq.example.com';

/** Fence languages to Highlights' lexers; others stay plain text. */
const LEXERS: Record<string, string> = {
    bash: 'shellscript',
    sh: 'shellscript',
    shell: 'shellscript',
    json: 'json',
    yaml: 'yaml',
    yml: 'yaml',
    dotenv: 'dotenv',
    env: 'dotenv',
    docker: 'docker',
    dockerfile: 'docker',
    go: 'go',
    ts: 'typescript',
    typescript: 'typescript',
    tsx: 'tsx',
    sql: 'sql',
    ini: 'ini',
};

type Highlighter = import('@pierre/highlights/core').RegisteredHighlighter;
let highlighter: Promise<Highlighter> | undefined;

function loadHighlighter(): Promise<Highlighter> {
    highlighter ??= (async () => {
        const core = await import('@pierre/highlights/core');
        const names = [...new Set(Object.values(LEXERS))];
        const langs = await Promise.all(names.map((name) => import(`@pierre/highlights/langs/${name}`)));
        const [light, dark] = await Promise.all([
            import('@pierre/highlights/themes/pierre-light'),
            import('@pierre/highlights/themes/pierre-dark'),
        ]);

        return core.createHighlighter({
            langs: langs.map((lang) => lang.default),
            themes: [light.default, dark.default],
        });
    })();

    return highlighter;
}

/**
 * Highlight fenced code while building, so the server-rendered page already has
 * its colors and the browser loads no highlighter for the documentation.
 */
export function rehypeHighlight() {
    return async (tree: Node) => {
        const blocks: { pre: Node; code: string; lang: string }[] = [];
        visit(tree, (node, parent) => {
            if (node.type !== 'element' || node.tagName !== 'code' || parent?.tagName !== 'pre') {
                return;
            }
            const classes = (node.properties?.className as string[] | undefined) ?? [];
            const fence = classes.find((name) => name.startsWith('language-'))?.slice('language-'.length);
            const lang = fence ? LEXERS[fence] : undefined;
            if (lang) {
                blocks.push({ pre: parent, code: text(node).replace(/\n$/, ''), lang });
            }
        });
        if (blocks.length === 0) {
            return;
        }

        const h = await loadHighlighter();
        for (const { pre, code, lang } of blocks) {
            const html = h.codeToHtml(code.replaceAll(ORIGIN_TOKEN, ORIGIN_PLACEHOLDER), {
                lang,
                themes: { light: 'pierre-light', dark: 'pierre-dark' },
                defaultColor: 'light-dark()',
            });
            pre.properties = { ...pre.properties, dataHtml: new TextDecoder().decode(html) };
        }
    };
}
