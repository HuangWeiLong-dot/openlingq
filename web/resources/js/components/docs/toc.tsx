import { TextAlignLeftIcon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { useEffect, useState } from 'react';

import { useDocsStrings } from '@/components/docs/strings';
import type { DocsHeading } from '@/components/docs/types';
import { cn } from '@/lib/utils';

/** The id of the heading the reader is at: the last one scrolled past the top of the screen. */
export function useActiveHeading(toc: DocsHeading[]) {
    const [active, setActive] = useState<string | null>(null);

    useEffect(() => {
        if (toc.length === 0) {
            return;
        }
        function update() {
            let current: string | null = toc[0].id;
            for (const heading of toc) {
                const element = document.getElementById(heading.id);
                if (element && element.getBoundingClientRect().top < 180) {
                    current = heading.id;
                }
            }
            // At the very bottom, the last headings can't reach the top.
            if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 4) {
                current = toc[toc.length - 1].id;
            }
            setActive(current);
        }
        update();
        window.addEventListener('scroll', update, { passive: true });
        window.addEventListener('resize', update);

        return () => {
            window.removeEventListener('scroll', update);
            window.removeEventListener('resize', update);
        };
    }, [toc]);

    return active;
}

export function TocList({
    toc,
    active,
    onNavigate,
}: {
    toc: DocsHeading[];
    active: string | null;
    onNavigate?: () => void;
}) {
    return (
        <ul className="flex flex-col border-s border-foreground/10 text-[13px]">
            {toc.map((heading) => (
                <li key={heading.id}>
                    <a
                        href={`#${heading.id}`}
                        onClick={onNavigate}
                        aria-current={heading.id === active ? 'location' : undefined}
                        className={cn(
                            '-ms-px block border-s border-transparent py-1 leading-snug text-muted-foreground transition-colors hover:text-foreground',
                            heading.depth === 3 ? 'ps-6' : 'ps-3',
                            heading.id === active && 'border-yellow-500 text-foreground',
                        )}
                    >
                        {heading.text}
                    </a>
                </li>
            ))}
        </ul>
    );
}

/** "On this page", beside the content on wide screens. */
export function DocsToc({ toc }: { toc: DocsHeading[] }) {
    const s = useDocsStrings();
    const active = useActiveHeading(toc);

    if (toc.length === 0) {
        return null;
    }

    return (
        <div className="flex flex-col gap-3">
            <p className="flex items-center gap-2 text-xs font-medium text-muted-foreground">
                <HugeiconsIcon icon={TextAlignLeftIcon} className="size-3.5" />
                {s.onThisPage}
            </p>
            <TocList toc={toc} active={active} />
        </div>
    );
}
