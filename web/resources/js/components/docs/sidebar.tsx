import { ArrowDown01Icon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { DocsIcon } from '@/components/docs/icons';
import { useDocsStrings } from '@/components/docs/strings';
import type { DocsNode } from '@/components/docs/types';
import { cn } from '@/lib/utils';

function contains(node: DocsNode, url: string): boolean {
    return node.url === url || (node.children ?? []).some((child) => contains(child, url));
}

const item =
    'flex items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-muted/70 hover:text-foreground';

function PageLink({
    node,
    current,
    nested,
    onNavigate,
}: {
    node: DocsNode;
    current: string;
    nested?: boolean;
    onNavigate?: () => void;
}) {
    const s = useDocsStrings();
    const active = node.url === current;

    return (
        <Link
            href={node.url ?? '/docs'}
            onClick={onNavigate}
            aria-current={active ? 'page' : undefined}
            className={cn(
                item,
                nested && 'relative rounded-s-none ps-3 before:absolute before:inset-y-0 before:-start-px before:w-px',
                active && 'bg-muted font-medium text-foreground',
                active && nested && 'before:bg-yellow-500',
            )}
        >
            {!nested && node.icon && (
                <DocsIcon
                    name={node.icon}
                    className={cn('size-4 shrink-0', active && 'text-yellow-600 dark:text-yellow-400')}
                />
            )}
            <span className="truncate">{node.overview ? s.overview : node.title}</span>
        </Link>
    );
}

function Folder({ node, current, onNavigate }: { node: DocsNode; current: string; onNavigate?: () => void }) {
    const inside = contains(node, current);
    const [open, setOpen] = useState(inside);

    return (
        <li>
            <button
                type="button"
                aria-expanded={open}
                onClick={() => setOpen(!open)}
                className={cn(item, 'w-full text-start', inside && 'text-foreground')}
            >
                {node.icon && (
                    <DocsIcon
                        name={node.icon}
                        className={cn('size-4 shrink-0', inside && 'text-yellow-600 dark:text-yellow-400')}
                    />
                )}
                <span className="truncate">{node.title}</span>
                <HugeiconsIcon
                    icon={ArrowDown01Icon}
                    className={cn('ms-auto size-4 shrink-0 transition-transform', !open && '-rotate-90')}
                />
            </button>
            {open && (
                <ul className="ms-[1.15rem] mt-0.5 mb-1 flex flex-col border-s border-foreground/10">
                    {(node.children ?? []).map((child) => (
                        <li key={child.url ?? child.title}>
                            <PageLink node={child} current={current} nested onNavigate={onNavigate} />
                        </li>
                    ))}
                </ul>
            )}
        </li>
    );
}

/** The documentation's page tree, grouped under its separators. */
export function DocsSidebar({
    tree,
    current,
    onNavigate,
}: {
    tree: DocsNode[];
    current: string;
    onNavigate?: () => void;
}) {
    return (
        <nav aria-label="Docs">
            <ul className="flex flex-col gap-0.5">
                {tree.map((node, index) =>
                    node.type === 'separator' ? (
                        <li
                            key={`sep-${index}`}
                            className="mt-5 mb-1 px-2.5 font-mono text-[11px] tracking-[0.12em] text-muted-foreground/80 uppercase first:mt-0"
                        >
                            {node.title}
                        </li>
                    ) : node.type === 'folder' ? (
                        // Remount when the page changes, so the folder of the new page opens.
                        <Folder
                            key={`${node.title}-${contains(node, current)}`}
                            node={node}
                            current={current}
                            onNavigate={onNavigate}
                        />
                    ) : (
                        <li key={node.url}>
                            <PageLink node={node} current={current} onNavigate={onNavigate} />
                        </li>
                    ),
                )}
            </ul>
        </nav>
    );
}
