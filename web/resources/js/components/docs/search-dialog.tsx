import { File01Icon, Search01Icon, TextAlignLeftIcon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { router, usePage } from '@inertiajs/react';
import { useEffect, useMemo, useState, type ReactNode } from 'react';

import { useDocsStrings } from '@/components/docs/strings';
import type { SearchEntry } from '@/components/docs/types';
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command';
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog';
import { Kbd } from '@/components/ui/kbd';
import { useI18n } from '@/lib/i18n';
import { localize } from '@/lib/seo';
import { cn } from '@/lib/utils';

/** Lowercase, without accents, so "reseña" matches "resena". */
function fold(text: string) {
    return text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
}

interface Indexed extends SearchEntry {
    folded: { page: string; heading: string; text: string };
}

let cached: { locale: string; entries: Promise<Indexed[]> } | null = null;

/** The index (handlers/docsearch), fetched once per language. */
function loadIndex(locale: string, prefix: string) {
    if (cached?.locale !== locale) {
        const entries = fetch(localize(prefix, '/docs/search.json'), { headers: { Accept: 'application/json' } })
            .then((response) => response.json() as Promise<SearchEntry[]>)
            .then((list) =>
                list.map((entry) => ({
                    ...entry,
                    folded: { page: fold(entry.page), heading: fold(entry.heading ?? ''), text: fold(entry.text) },
                })),
            );
        entries.catch(() => (cached = null));
        cached = { locale, entries };
    }

    return cached.entries;
}

/** Every word of the query must appear; titles count most, then headings, then text. */
function search(entries: Indexed[], query: string) {
    const terms = fold(query).split(/\s+/).filter(Boolean);
    if (terms.length === 0) {
        return [];
    }

    return entries
        .map((entry) => {
            let score = 0;
            for (const term of terms) {
                const inPage = entry.folded.page.includes(term);
                const inHeading = entry.folded.heading.includes(term);
                const inText = entry.folded.text.includes(term);
                if (!inPage && !inHeading && !inText) {
                    return null;
                }
                score += (inHeading ? 6 : 0) + (inPage ? (entry.heading ? 2 : 8) : 0) + (inText ? 1 : 0);
            }

            return { entry, score };
        })
        .filter((result) => result !== null)
        .sort((a, b) => b.score - a.score)
        .slice(0, 24)
        .map((result) => result.entry);
}

/** A few words of the text around the first match, with the matches marked. */
function Snippet({ text, query }: { text: string; query: string }) {
    const terms = fold(query).split(/\s+/).filter(Boolean);
    const folded = fold(text);
    // Folding can change lengths only for rare characters; the snippet stays close.
    const first = Math.min(...terms.map((term) => folded.indexOf(term)).filter((i) => i >= 0), Infinity);
    const start = Number.isFinite(first) ? Math.max(0, first - 40) : 0;
    const slice = text.slice(start, start + 160);
    const pattern = new RegExp(`(${terms.map((t) => t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|')})`, 'gi');
    const parts: ReactNode[] = slice.split(pattern).map((part, i) =>
        i % 2 === 1 ? (
            <mark key={i} className="rounded-sm bg-yellow-300/50 text-foreground dark:bg-yellow-400/30">
                {part}
            </mark>
        ) : (
            part
        ),
    );

    return (
        <span className="line-clamp-2 text-xs text-muted-foreground">
            {start > 0 && '…'}
            {parts}
        </span>
    );
}

/** ⌘K (or Ctrl K, or /) opens the search from anywhere in the documentation. */
export function useSearchHotkey(open: () => void) {
    useEffect(() => {
        function onKeyDown(event: KeyboardEvent) {
            const target = event.target as HTMLElement | null;
            const typing = target?.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target?.tagName ?? '');
            if ((event.key === 'k' && (event.metaKey || event.ctrlKey)) || (event.key === '/' && !typing)) {
                event.preventDefault();
                open();
            }
        }
        window.addEventListener('keydown', onKeyDown);

        return () => window.removeEventListener('keydown', onKeyDown);
    }, [open]);
}

export function SearchTrigger({ onClick, className }: { onClick: () => void; className?: string }) {
    const s = useDocsStrings();

    return (
        <button
            type="button"
            onClick={onClick}
            className={cn(
                'flex h-9 w-full items-center gap-2 rounded-lg border bg-muted/40 px-2.5 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground',
                className,
            )}
        >
            <HugeiconsIcon icon={Search01Icon} className="size-4" />
            {s.search}
            <span className="ms-auto hidden items-center gap-0.5 sm:flex">
                <Kbd>⌘</Kbd>
                <Kbd>K</Kbd>
            </span>
        </button>
    );
}

export function SearchDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
    const s = useDocsStrings();
    const { locale } = useI18n();
    const prefix = usePage().props.seo?.prefix ?? '';
    const [query, setQuery] = useState('');
    const [entries, setEntries] = useState<Indexed[] | null>(null);

    useEffect(() => {
        if (!open) {
            return;
        }
        let cancelled = false;
        loadIndex(locale, prefix)
            .then((list) => !cancelled && setEntries(list))
            .catch(() => !cancelled && setEntries([]));

        return () => {
            cancelled = true;
        };
    }, [open, locale, prefix]);

    const results = useMemo(() => (entries ? search(entries, query) : []), [entries, query]);

    function go(url: string) {
        onOpenChange(false);
        setQuery('');
        router.visit(localize(prefix, url));
    }

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent
                className="top-[12vh] translate-y-0 gap-0 overflow-hidden p-0 sm:max-w-xl"
                showCloseButton={false}
            >
                <DialogTitle className="sr-only">{s.search}</DialogTitle>
                <Command shouldFilter={false} className="rounded-none">
                    <CommandInput value={query} onValueChange={setQuery} placeholder={s.searchPlaceholder} autoFocus />
                    <CommandList className="max-h-[min(60vh,28rem)]">
                        {query.trim() !== '' && entries === null && (
                            <p className="py-6 text-center text-sm text-muted-foreground">{s.searchLoading}</p>
                        )}
                        {query.trim() !== '' && entries !== null && <CommandEmpty>{s.noResults}</CommandEmpty>}
                        {results.length > 0 && (
                            <CommandGroup>
                                {results.map((entry) => (
                                    <CommandItem
                                        key={entry.url}
                                        value={entry.url}
                                        onSelect={() => go(entry.url)}
                                        className="flex items-start gap-3 py-2.5"
                                    >
                                        <HugeiconsIcon
                                            icon={entry.heading ? TextAlignLeftIcon : File01Icon}
                                            className="mt-0.5 size-4 shrink-0 text-muted-foreground"
                                        />
                                        <span className="flex min-w-0 flex-col gap-0.5">
                                            <span className="truncate text-sm font-medium">
                                                {entry.heading ? (
                                                    <>
                                                        <span className="text-muted-foreground">{entry.page} › </span>
                                                        {entry.heading}
                                                    </>
                                                ) : (
                                                    entry.page
                                                )}
                                            </span>
                                            {entry.text && <Snippet text={entry.text} query={query} />}
                                        </span>
                                    </CommandItem>
                                ))}
                            </CommandGroup>
                        )}
                    </CommandList>
                </Command>
            </DialogContent>
        </Dialog>
    );
}
