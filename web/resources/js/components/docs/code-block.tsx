import type { Language, RegisteredHighlighter } from '@pierre/highlights/core';
import { useEffect, useState, type ReactNode } from 'react';

import { useDocsStrings } from '@/components/docs/strings';
import { CheckIcon, CopyIcon } from '@/components/icons';
import { cn } from '@/lib/utils';

type Lexer = [name: string, load: () => Promise<{ default: Language }>];

/**
 * The lexers the documentation's code blocks use, by fence language. Each one
 * loads the first time a page shows it, with Pierre's Highlights like the
 * app's own code blocks (components/code-block.tsx).
 */
const LEXERS: Record<string, Lexer> = {
    bash: ['shellscript', () => import('@pierre/highlights/langs/shellscript')],
    json: ['json', () => import('@pierre/highlights/langs/json')],
    yaml: ['yaml', () => import('@pierre/highlights/langs/yaml')],
    dotenv: ['dotenv', () => import('@pierre/highlights/langs/dotenv')],
    docker: ['docker', () => import('@pierre/highlights/langs/docker')],
    go: ['go', () => import('@pierre/highlights/langs/go')],
    ts: ['typescript', () => import('@pierre/highlights/langs/typescript')],
    tsx: ['tsx', () => import('@pierre/highlights/langs/tsx')],
    sql: ['sql', () => import('@pierre/highlights/langs/sql')],
    ini: ['ini', () => import('@pierre/highlights/langs/ini')],
};
const ALIASES: Record<string, string> = {
    sh: 'bash',
    shell: 'bash',
    shellscript: 'bash',
    env: 'dotenv',
    dockerfile: 'docker',
    typescript: 'ts',
    yml: 'yaml',
};

const highlighters = new Map<string, Promise<RegisteredHighlighter>>();

function highlighter([name, load]: Lexer) {
    let loaded = highlighters.get(name);
    if (!loaded) {
        loaded = Promise.all([
            import('@pierre/highlights/core'),
            load(),
            import('@pierre/highlights/themes/pierre-light'),
            import('@pierre/highlights/themes/pierre-dark'),
        ]).then(([core, lang, light, dark]) =>
            core.createHighlighter({ langs: [lang.default], themes: [light.default, dark.default] }),
        );
        highlighters.set(name, loaded);
    }

    return loaded;
}

function useHighlighted(code: string, language: string | undefined) {
    const lexer = language ? LEXERS[ALIASES[language] ?? language] : undefined;
    const [html, setHtml] = useState<{ code: string; html: string } | null>(null);

    useEffect(() => {
        if (!lexer) {
            return;
        }
        let cancelled = false;
        highlighter(lexer)
            .then((h) => {
                const bytes = h.codeToHtml(code, {
                    lang: lexer[0],
                    themes: { light: 'pierre-light', dark: 'pierre-dark' },
                    defaultColor: 'light-dark()',
                });
                if (!cancelled) setHtml({ code, html: new TextDecoder().decode(bytes) });
            })
            .catch((error: unknown) => console.error('[highlights]', error));

        return () => {
            cancelled = true;
        };
    }, [code, lexer]);

    return html?.code === code ? html.html : null;
}

export function CopyButton({ text, className }: { text: () => string; className?: string }) {
    const s = useDocsStrings();
    const [copied, setCopied] = useState(false);

    return (
        <button
            type="button"
            aria-label={copied ? s.copied : s.copy}
            className={cn(
                'grid size-7 place-items-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground [&_svg]:size-3.5',
                className,
            )}
            onClick={() => {
                void navigator.clipboard.writeText(text());
                setCopied(true);
                setTimeout(() => setCopied(false), 1500);
            }}
        >
            {copied ? <CheckIcon /> : <CopyIcon />}
        </button>
    );
}

/** A fenced code block: highlighted once its lexer loads, with a copy button and an optional file name. */
export function DocsCodeBlock({
    code,
    language,
    title,
    html: prebuilt,
}: {
    code: string;
    language?: string;
    title?: ReactNode;
    /** Markup highlighted while building; without it, the block highlights once its lexer loads. */
    html?: string;
}) {
    const value = code.replace(/\n$/, '');
    const loaded = useHighlighted(prebuilt ? '' : value, prebuilt ? undefined : language);
    const html = prebuilt ?? loaded;
    const body = 'overflow-x-auto p-3.5 pe-12 font-mono text-[13px] leading-relaxed';

    return (
        <figure className="group/code relative my-5 overflow-hidden rounded-xl border bg-muted/40 dark:bg-muted/20">
            {title && (
                <figcaption className="flex h-9 items-center border-b px-3.5 font-mono text-xs text-muted-foreground">
                    {title}
                </figcaption>
            )}
            {html ? (
                <div
                    className={cn('[&_pre]:!bg-transparent [&_pre]:whitespace-pre', body)}
                    // Highlights escapes the code; the markup is its own.
                    dangerouslySetInnerHTML={{ __html: html }}
                />
            ) : (
                <pre className={body}>
                    <code>{value}</code>
                </pre>
            )}
            <CopyButton
                text={() => value}
                className={cn('absolute right-2 bg-background/80 backdrop-blur', title ? 'top-11' : 'top-2')}
            />
        </figure>
    );
}
