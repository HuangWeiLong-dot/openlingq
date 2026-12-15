import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { ArrowRightIcon, CheckIcon, ChevronDownIcon, PartyPopperIcon } from '@/components/icons';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { Drawer, DrawerContent, DrawerTitle } from '@/components/ui/drawer';
import { InsetCard } from '@/components/ui/inset-card';
import { Progress } from '@/components/ui/progress';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';
import type { Onboarding, OnboardingStep, OnboardingStepKey } from '@/types/inertia';

const FOLDED_KEY = 'openlingq:onboarding-folded';
const MOBILE_QUERY = '(max-width: 767px)';

// The layout remounts on every visit, so the fold is kept here between pages
// instead of being read again (and flashing) each time.
let remembered: boolean | null = null;

/**
 * The setup guide that floats in the corner of the app until the reader has
 * done their first steps. Folding it is remembered in the browser; "Don't show
 * again" and "Close" put it away on the server for good.
 */
export function OnboardingBuddy() {
    const { onboarding } = usePage().props;
    const { t } = useI18n();
    const [folded, setFolded] = useState<boolean | null>(remembered);
    const [animate, setAnimate] = useState(false);
    const [sheetOpen, setSheetOpen] = useState(false);

    useEffect(() => {
        remembered ??= localStorage.getItem(FOLDED_KEY) === '1';
        setFolded(remembered);
    }, []);

    if (!onboarding || folded === null) {
        return null;
    }

    const fold = (next: boolean) => {
        remembered = next;
        localStorage.setItem(FOLDED_KEY, next ? '1' : '0');
        setAnimate(true);
        setFolded(next);
    };
    const dismiss = () => router.post('/onboarding/dismissal', {}, { preserveScroll: true });
    // On phones the card would cover the text, so it waits as a pill and opens as a sheet.
    const open = () => (window.matchMedia(MOBILE_QUERY).matches ? setSheetOpen(true) : fold(false));

    return (
        <>
            <Pill onboarding={onboarding} onClick={open} animate={animate} className={cn(!folded && 'md:hidden')} />
            {!folded && (
                <div
                    className={cn(
                        'fixed right-4 bottom-4 z-40 hidden w-[22rem] md:block',
                        animate &&
                            'motion-safe:animate-in motion-safe:duration-300 motion-safe:fade-in motion-safe:slide-in-from-bottom-2',
                    )}
                >
                    <Guide
                        onboarding={onboarding}
                        onHide={() => fold(true)}
                        onDismiss={dismiss}
                        className="max-h-[calc(100svh-2rem)] overflow-y-auto shadow-lg"
                    />
                </div>
            )}
            <Drawer open={sheetOpen} onOpenChange={setSheetOpen} showSwipeHandle>
                <DrawerContent>
                    <div className="overflow-y-auto overscroll-contain p-2 pb-[max(0.5rem,env(safe-area-inset-bottom))]">
                        <DrawerTitle className="sr-only">{t.app.onboarding.label}</DrawerTitle>
                        <Guide
                            onboarding={onboarding}
                            onHide={() => setSheetOpen(false)}
                            onDismiss={dismiss}
                            className="bg-transparent ring-0 dark:bg-transparent"
                        />
                    </div>
                </DrawerContent>
            </Drawer>
        </>
    );
}

function Pill({
    onboarding,
    onClick,
    animate,
    className,
}: {
    onboarding: Onboarding;
    onClick: () => void;
    animate: boolean;
    className?: string;
}) {
    const { t, format } = useI18n();

    return (
        <button
            type="button"
            onClick={onClick}
            aria-label={t.app.onboarding.show}
            className={cn(
                'fixed right-4 bottom-[max(1rem,env(safe-area-inset-bottom))] z-40 flex items-center gap-2 rounded-full border bg-popover py-1 pr-3.5 pl-1 text-sm font-medium text-popover-foreground shadow-md transition-[transform,background-color] hover:bg-muted motion-safe:active:scale-[0.97] motion-reduce:transition-none',
                animate && 'motion-safe:animate-in motion-safe:duration-300 motion-safe:fade-in motion-safe:zoom-in-95',
                className,
            )}
        >
            <Buddy happy={onboarding.complete} className="size-7" />
            {onboarding.complete ? (
                t.app.onboarding.ready.title
            ) : (
                <span>
                    {t.app.onboarding.label}
                    <span className="text-muted-foreground tabular-nums">
                        {' · '}
                        {format('{done}/{total}', { done: onboarding.done, total: onboarding.total })}
                    </span>
                </span>
            )}
        </button>
    );
}

function Guide({
    onboarding,
    onHide,
    onDismiss,
    className,
}: {
    onboarding: Onboarding;
    onHide: () => void;
    onDismiss: () => void;
    className?: string;
}) {
    const { auth } = usePage().props;
    const { t, format, plural } = useI18n();
    const firstName = auth.user?.name.trim().split(/\s+/)[0];
    const greeting = firstName
        ? format(t.app.onboarding.greeting, { name: firstName })
        : t.app.onboarding.greetingAnonymous;

    if (onboarding.complete) {
        return (
            <InsetCard
                className={className}
                title={
                    <span className="flex items-center gap-3">
                        <Buddy happy className="size-10" />
                        {t.app.onboarding.ready.title}
                        <PartyPopperIcon className="size-4 text-muted-foreground" />
                    </span>
                }
                description={t.app.onboarding.ready.hint}
                footer={
                    <>
                        <span className="tabular-nums">
                            {plural(t.app.onboarding.ready.known, onboarding.known)}
                            {' · '}
                            {plural(t.app.library.lessonCount, onboarding.lessons)}
                        </span>
                        <Button size="sm" onClick={onDismiss}>
                            {t.app.onboarding.ready.close}
                        </Button>
                    </>
                }
            />
        );
    }

    const next = onboarding.steps.find((step) => !step.done);
    const encouragements: Partial<Record<OnboardingStepKey, string>> = t.app.onboarding.encouragement;
    const encouragement = next ? encouragements[next.key] : undefined;

    return (
        <InsetCard
            className={className}
            title={
                <span className="flex items-center gap-3">
                    <Buddy className="size-10" />
                    {greeting}
                </span>
            }
            description={encouragement}
            action={
                <Button
                    variant="ghost"
                    size="icon-sm"
                    className="-mt-1 -mr-2"
                    onClick={onHide}
                    aria-label={t.app.onboarding.hide}
                >
                    <ChevronDownIcon />
                </Button>
            }
            footer={
                <>
                    <button
                        type="button"
                        onClick={onDismiss}
                        className="rounded-sm underline-offset-4 hover:text-foreground hover:underline focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
                    >
                        {t.app.onboarding.dismiss}
                    </button>
                    <Button variant="ghost" size="xs" onClick={onHide}>
                        {t.app.onboarding.hide}
                    </Button>
                </>
            }
        >
            <Progress value={(onboarding.done / onboarding.total) * 100} className="-mt-1 gap-2">
                <span className="text-xs font-medium text-muted-foreground">{t.app.onboarding.label}</span>
                <span className="ml-auto text-xs text-muted-foreground tabular-nums">
                    {format(t.app.onboarding.progress, { done: onboarding.done, total: onboarding.total })}
                </span>
            </Progress>

            <ol className="-mx-2 -my-1 flex flex-col gap-0.5">
                {onboarding.steps.map((step, index) => (
                    <StepItem
                        key={step.key}
                        step={step}
                        number={index + 1}
                        current={step === next}
                        known={onboarding.known}
                    />
                ))}
            </ol>

            {onboarding.extras.length > 0 && (
                <Collapsible className="-mx-2 -mb-2 border-t pt-2">
                    <CollapsibleTrigger className="group/extras flex w-full items-center gap-1.5 rounded-md px-2 py-1 text-xs font-medium text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none">
                        {t.app.onboarding.extras}
                        <ChevronDownIcon className="size-3.5 transition-transform group-data-[panel-open]/extras:rotate-180 motion-reduce:transition-none" />
                    </CollapsibleTrigger>
                    <CollapsibleContent>
                        <ul className="flex flex-col gap-0.5 pt-1">
                            {onboarding.extras.map((step) => (
                                <StepItem key={step.key} step={step} known={onboarding.known} extra />
                            ))}
                        </ul>
                    </CollapsibleContent>
                </Collapsible>
            )}
        </InsetCard>
    );
}

function StepItem({
    step,
    number,
    current = false,
    extra = false,
    known,
}: {
    step: OnboardingStep;
    number?: number;
    current?: boolean;
    extra?: boolean;
    known: number;
}) {
    const { url } = usePage();
    const { t, plural } = useI18n();
    const copy = t.app.onboarding.steps[step.key];
    const hint =
        step.key === 'known' ? plural(t.app.onboarding.steps.known.hint, known) : t.app.onboarding.steps[step.key].hint;
    // No button to the page the reader is already on, like the language picker on the dashboard.
    const here = url.split('?')[0] === step.href;
    const showHint = current || (extra && !step.done);

    return (
        <li
            className={cn(
                'flex gap-3 rounded-lg px-2 py-1.5 transition-colors motion-reduce:transition-none',
                current && 'bg-muted/70 py-2.5 dark:bg-white/[0.04]',
            )}
        >
            <span
                className={cn(
                    'mt-px flex size-5 flex-none items-center justify-center rounded-full border text-[10px] font-semibold tabular-nums',
                    step.done && 'border-transparent bg-primary text-primary-foreground',
                    current && 'border-yellow-500 text-yellow-700 dark:text-yellow-400',
                    !step.done && !current && 'text-muted-foreground',
                    extra && !step.done && 'border-dashed',
                )}
            >
                {step.done ? (
                    <CheckIcon
                        className="size-3 motion-safe:animate-in motion-safe:duration-300 motion-safe:zoom-in-50"
                        strokeWidth={3}
                    />
                ) : (
                    number
                )}
            </span>
            <div className="flex min-w-0 flex-1 flex-col gap-1">
                <span
                    className={cn(
                        'leading-5',
                        step.done && 'text-muted-foreground line-through decoration-muted-foreground/50',
                        current && 'font-medium',
                        extra && !step.done && 'text-muted-foreground',
                    )}
                >
                    {copy.title}
                </span>
                {showHint && <span className="text-xs text-muted-foreground">{hint}</span>}
                {current && !here && (
                    <Button
                        size="sm"
                        className="mt-1 self-start"
                        nativeButton={false}
                        render={<Link href={step.href} />}
                    >
                        {copy.action}
                        <ArrowRightIcon data-icon="inline-end" />
                    </Button>
                )}
                {extra && !step.done && !here && (
                    <Link
                        href={step.href}
                        className="self-start text-xs font-medium underline-offset-4 hover:underline"
                    >
                        {copy.action}
                    </Link>
                )}
            </div>
        </li>
    );
}

/** The reading buddy: a little page with a sprout, smiling wider once you're set. */
function Buddy({ happy = false, className }: { happy?: boolean; className?: string }) {
    const { t } = useI18n();

    return (
        <svg
            viewBox="0 0 40 40"
            role="img"
            aria-label={t.app.onboarding.buddy}
            className={cn('flex-none motion-safe:transition-transform motion-safe:hover:-rotate-6', className)}
        >
            <path
                d="M20 9.5c0-3 1.6-5.4 4.6-6.2-.2 3-1.8 5.3-4.6 6.2Z"
                className="fill-emerald-500 dark:fill-emerald-400"
            />
            <path
                d="M20 9.5V6.5"
                className="stroke-emerald-600 dark:stroke-emerald-400"
                strokeWidth="1.4"
                strokeLinecap="round"
            />
            <rect x="5" y="9" width="30" height="27" rx="11" className="fill-amber-300 dark:fill-amber-300" />
            <rect
                x="5"
                y="9"
                width="30"
                height="27"
                rx="11"
                className="fill-none stroke-amber-500/60"
                strokeWidth="1"
            />
            <circle cx="11.5" cy="25" r="2.4" className="fill-rose-400/45" />
            <circle cx="28.5" cy="25" r="2.4" className="fill-rose-400/45" />
            {happy ? (
                <>
                    <path
                        d="M12.5 20.5q2.5-2.6 5 0"
                        className="fill-none stroke-neutral-900"
                        strokeWidth="1.8"
                        strokeLinecap="round"
                    />
                    <path
                        d="M22.5 20.5q2.5-2.6 5 0"
                        className="fill-none stroke-neutral-900"
                        strokeWidth="1.8"
                        strokeLinecap="round"
                    />
                    <path d="M15 25.5q5 5.5 10 0Z" className="fill-neutral-900" />
                </>
            ) : (
                <>
                    <ellipse cx="15" cy="20.5" rx="1.7" ry="2.1" className="fill-neutral-900" />
                    <ellipse cx="25" cy="20.5" rx="1.7" ry="2.1" className="fill-neutral-900" />
                    <path
                        d="M16.5 26q3.5 3 7 0"
                        className="fill-none stroke-neutral-900"
                        strokeWidth="1.8"
                        strokeLinecap="round"
                    />
                </>
            )}
        </svg>
    );
}
