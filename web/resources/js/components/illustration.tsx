import { cn } from '@/lib/utils';

export type IllustrationName =
    | 'balloon-ride'
    | 'book'
    | 'books'
    | 'globe'
    | 'moon'
    | 'paper-boat'
    | 'pear'
    | 'speech'
    | 'sprout'
    | 'sprout-bloom'
    | 'star'
    | 'teacup';

/**
 * A little watercolor, cut out of its paper like a charm. They are painted from
 * the programs in resources/illustrations; see the README there to repaint one.
 * They decorate, so they are hidden from screen readers unless given an alt.
 */
export function Illustration({ name, alt, className }: { name: IllustrationName; alt?: string; className?: string }) {
    return (
        <img
            src={`/illustrations/${name}.webp`}
            alt={alt ?? ''}
            aria-hidden={alt ? undefined : true}
            draggable={false}
            decoding="async"
            className={cn(
                'pointer-events-none h-auto object-contain select-none [filter:drop-shadow(0_1px_1px_rgb(0_0_0/0.12))_drop-shadow(0_6px_12px_rgb(0_0_0/0.10))]',
                className,
            )}
        />
    );
}
