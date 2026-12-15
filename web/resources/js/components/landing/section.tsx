import { Add01Icon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon, type IconSvgElement } from '@hugeicons/react';
import type { ReactNode } from 'react';

import { cn } from '@/lib/utils';

import { Reveal } from './motion';

/** Yellow like a highlighter, with dark ink: the one loud button on a page. */
export const primaryCta =
    'group inline-flex h-11 items-center justify-center gap-2 rounded-xl bg-[linear-gradient(#fde047,#facc15)] px-5 text-[15px] font-semibold tracking-[-0.01em] text-yellow-950 shadow-[0_0_0_1px_#ca8a04,inset_0_1px_0_rgb(255_255_255/0.45),0_8px_24px_-6px_rgb(234_179_8/0.55)] transition-[filter,scale] duration-150 hover:brightness-[1.04] active:scale-[0.98]';

export const secondaryCta =
    'inline-flex h-11 items-center justify-center gap-2 rounded-xl bg-white px-5 text-[15px] font-medium tracking-[-0.01em] shadow-[0_0_0_1px_var(--border),0_1px_2px_rgb(0_0_0/0.05)] transition-colors hover:bg-neutral-50 dark:bg-background dark:shadow-[0_0_0_1px_rgb(255_255_255/0.12)] dark:hover:bg-muted/60';

/** A section between the page's vertical guides, with "+" marks at its top corners. */
export function Section({
    id,
    children,
    className,
    bleed,
}: {
    id?: string;
    children: ReactNode;
    className?: string;
    bleed?: ReactNode;
}) {
    return (
        <section id={id} className="relative scroll-mt-20 border-t border-foreground/[0.06]">
            {bleed}
            <div className="relative mx-auto max-w-6xl border-x border-foreground/[0.06]">
                <HugeiconsIcon
                    icon={Add01Icon}
                    aria-hidden="true"
                    className="absolute -top-[7px] -left-[7px] size-3.5 text-foreground/25"
                    strokeWidth={1.5}
                />
                <HugeiconsIcon
                    icon={Add01Icon}
                    aria-hidden="true"
                    className="absolute -top-[7px] -right-[7px] size-3.5 text-foreground/25"
                    strokeWidth={1.5}
                />
                <div className={cn('px-6 py-20 sm:px-10 sm:py-28', className)}>{children}</div>
            </div>
        </section>
    );
}

export function Eyebrow({ children, icon }: { children: ReactNode; icon?: IconSvgElement }) {
    return (
        <p className="inline-flex items-center gap-2 font-mono text-[11.5px] font-medium tracking-[0.12em] text-yellow-700 uppercase dark:text-yellow-400">
            {icon ? (
                <HugeiconsIcon icon={icon} className="size-3.5" aria-hidden="true" />
            ) : (
                <span className="size-1.5 rounded-full bg-yellow-500" />
            )}
            {children}
        </p>
    );
}

/** An eyebrow, a heading whose second half fades to grey, and a description. */
export function Heading({
    eyebrow,
    icon,
    title,
    titleAccent,
    description,
    center,
}: {
    eyebrow: string;
    icon?: IconSvgElement;
    title: string;
    titleAccent?: string;
    description?: ReactNode;
    center?: boolean;
}) {
    return (
        <Reveal className={cn('flex max-w-2xl flex-col gap-4', center && 'mx-auto items-center text-center')}>
            <Eyebrow icon={icon}>{eyebrow}</Eyebrow>
            <h2 className="text-[2rem] leading-[1.05] font-semibold tracking-[-0.045em] text-balance sm:text-5xl">
                {title} {titleAccent && <span className="text-muted-foreground">{titleAccent}</span>}
            </h2>
            {description && (
                <p className="text-[17px] leading-relaxed text-pretty text-muted-foreground">{description}</p>
            )}
        </Reveal>
    );
}
