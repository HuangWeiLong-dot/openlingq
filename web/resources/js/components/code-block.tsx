import type { RegisteredHighlighter, ThemedToken } from '@pierre/highlights/core';
import { useEffect, useState } from 'react';

import { CheckIcon, CopyIcon } from '@/components/icons';
import { Button } from '@/components/ui/button';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';

export type CodeLanguage = 'json' | 'shellscript';

let highlighter: Promise<RegisteredHighlighter> | null = null;

/**
 * Pierre's Highlights, with only the lexers and themes the app shows, loaded
 * on first use so pages without code don't download them.
 */
function loadHighlighter() {
    highlighter ??= Promise.all([
        import('@pierre/highlights/core'),
        import('@pierre/highlights/langs/json'),
        import('@pierre/highlights/langs/shellscript'),
        import('@pierre/highlights/themes/pierre-light'),
        import('@pierre/highlights/themes/pierre-dark'),
    ]).then(([core, json, shell, light, dark]) =>
        core.createHighlighter({ langs: [json.default, shell.default], themes: [light.default, dark.default] }),
    );

    return highlighter;
}

/** Highlighted HTML for the code, or null until the highlighter has loaded. */
function useHighlighted(code: string, lang: CodeLanguage) {
    const [html, setHtml] = useState<string | null>(null);

    useEffect(() => {
        let cancelled = false;
        loadHighlighter()
            .then((h) => {
                if (cancelled) {
                    return;
                }
                const bytes = h.codeToHtml(code, {
                    lang,
                    themes: { light: 'pierre-light', dark: 'pierre-dark' },
                    defaultColor: 'light-dark()',
                });
                setHtml(new TextDecoder().decode(bytes));
            })
            .catch((error: unknown) => {
                console.error('[highlights]', error);
                if (!cancelled) setHtml(null);
            });

        return () => {
            cancelled = true;
        };
    }, [code, lang]);

    return html;
}

/**
 * Each line's tokens in one theme, for code drawn by hand (with line numbers,
 * say), or null until the highlighter has loaded.
 */
export function useCodeTokens(code: string, lang: CodeLanguage, theme: 'pierre-light' | 'pierre-dark') {
    const [tokens, setTokens] = useState<ThemedToken[][] | null>(null);

    useEffect(() => {
        let cancelled = false;
        loadHighlighter()
            .then((h) => !cancelled && setTokens(h.codeToTokens(code, { lang, theme }).tokens))
            .catch(() => !cancelled && setTokens(null));

        return () => {
            cancelled = true;
        };
    }, [code, lang, theme]);

    return tokens;
}

/** A code snippet with syntax highlighting and a copy button. */
export function CodeBlock({ code, lang, className }: { code: string; lang: CodeLanguage; className?: string }) {
    const { t } = useI18n();
    const html = useHighlighted(code, lang);
    const [copied, setCopied] = useState(false);

    return (
        <div className={cn('relative', className)}>
            {html ? (
                <div
                    className="overflow-x-auto rounded-lg border bg-muted/50 font-mono text-xs leading-relaxed [&_pre]:!bg-transparent [&_pre]:p-3 [&_pre]:pe-10 [&_pre]:break-all [&_pre]:whitespace-pre-wrap"
                    // Highlights escapes the code; the markup is its own.
                    dangerouslySetInnerHTML={{ __html: html }}
                />
            ) : (
                <pre className="overflow-x-auto rounded-lg border bg-muted/50 p-3 pe-10 font-mono text-xs leading-relaxed break-all whitespace-pre-wrap">
                    {code}
                </pre>
            )}
            <Button
                variant="ghost"
                size="icon-xs"
                className="absolute top-2 right-2"
                aria-label={t.app.tokens.copy}
                onClick={() => {
                    void navigator.clipboard.writeText(code);
                    setCopied(true);
                    setTimeout(() => setCopied(false), 1500);
                }}
            >
                {copied ? <CheckIcon /> : <CopyIcon />}
            </Button>
        </div>
    );
}
