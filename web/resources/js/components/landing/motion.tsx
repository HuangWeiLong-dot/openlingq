import { useEffect, useRef, useState, type ReactNode } from 'react';

import { cn } from '@/lib/utils';

import styles from './landing.module.css';

function prefersReducedMotion() {
    return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

/** Calls back once, the first time the element is on screen. */
function useOnScreen<T extends Element>(onEnter: () => void, margin = '0px 0px -12% 0px') {
    const ref = useRef<T>(null);
    const callback = useRef(onEnter);

    useEffect(() => {
        callback.current = onEnter;
    });

    useEffect(() => {
        const element = ref.current;
        if (!element) {
            return;
        }
        const observer = new IntersectionObserver(
            ([entry]) => {
                if (entry?.isIntersecting) {
                    callback.current();
                    observer.disconnect();
                }
            },
            { rootMargin: margin },
        );
        observer.observe(element);
        return () => observer.disconnect();
    }, [margin]);

    return ref;
}

/** Rises and fades in the first time it scrolls into view. */
export function Reveal({
    children,
    delay = 0,
    className,
}: {
    children: ReactNode;
    delay?: number;
    className?: string;
}) {
    const [shown, setShown] = useState(false);
    const ref = useOnScreen<HTMLDivElement>(() => setShown(true));

    return (
        <div
            ref={ref}
            className={cn(styles.reveal, shown && styles.revealed, className)}
            style={{ transitionDelay: `${delay}ms` }}
        >
            {children}
        </div>
    );
}

/** A card whose border lights up around the pointer. */
export function GlowCard({ children, className }: { children: ReactNode; className?: string }) {
    const ref = useRef<HTMLDivElement>(null);

    return (
        <div
            ref={ref}
            onPointerMove={(event) => {
                const element = ref.current;
                if (!element) {
                    return;
                }
                const box = element.getBoundingClientRect();
                element.style.setProperty('--x', `${event.clientX - box.left}px`);
                element.style.setProperty('--y', `${event.clientY - box.top}px`);
            }}
            className={cn(styles.glow, className)}
        >
            {children}
        </div>
    );
}

/** Tilted back at first, flat once scrolled up to the middle of the screen. */
export function ScrollTilt({ children, className }: { children: ReactNode; className?: string }) {
    const ref = useRef<HTMLDivElement>(null);

    useEffect(() => {
        const element = ref.current;
        if (!element || prefersReducedMotion()) {
            return;
        }
        let frame = 0;
        const update = () => {
            frame = 0;
            const box = element.getBoundingClientRect();
            const viewport = window.innerHeight;
            // 1 when the top sits at the bottom 85% of the screen, 0 at 25%.
            const progress = (box.top - viewport * 0.25) / (viewport * 0.6);
            element.style.setProperty('--tilt', String(Math.min(1, Math.max(0, progress))));
        };
        const onScroll = () => {
            if (!frame) {
                frame = requestAnimationFrame(update);
            }
        };
        update();
        window.addEventListener('scroll', onScroll, { passive: true });
        window.addEventListener('resize', onScroll);
        return () => {
            cancelAnimationFrame(frame);
            window.removeEventListener('scroll', onScroll);
            window.removeEventListener('resize', onScroll);
        };
    }, []);

    return (
        <div ref={ref} className={cn(styles.tilt, className)}>
            {children}
        </div>
    );
}

/** A number counting up from zero when it comes into view. */
export function CountUp({
    value,
    locale,
    format,
}: {
    value: number;
    locale: string;
    format?: Intl.NumberFormatOptions;
}) {
    const formatter = new Intl.NumberFormat(locale, format);
    const [shown, setShown] = useState(value);
    const ref = useOnScreen<HTMLSpanElement>(() => {
        if (prefersReducedMotion()) {
            return;
        }
        const start = performance.now();
        const tick = (now: number) => {
            const t = Math.min(1, (now - start) / 1400);
            setShown(Math.round(value * (1 - Math.pow(1 - t, 4))));
            if (t < 1) {
                requestAnimationFrame(tick);
            }
        };
        setShown(0);
        requestAnimationFrame(tick);
    });

    return (
        <span ref={ref} className="tabular-nums">
            <span aria-hidden="true">{formatter.format(shown)}</span>
            <span className="sr-only">{formatter.format(value)}</span>
        </span>
    );
}
