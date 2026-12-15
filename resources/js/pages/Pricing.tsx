import {
    CodeIcon,
    Database01Icon,
    Download04Icon,
    LicenseIcon,
    Refresh01Icon,
    ServerStack01Icon,
    SparklesIcon,
    PackageIcon,
} from '@hugeicons/core-free-icons';
import { HugeiconsIcon, type IconSvgElement } from '@hugeicons/react';
import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { SegmentedControl } from '@/components/affect/segmented-control';
import { DiscordLogo } from '@/components/discord-logo';
import { Faq } from '@/components/faq';
import { Spinner } from '@/components/ui/spinner';
import MarketingLayout from '@/layouts/marketing-layout';
import { useI18n, type I18n } from '@/lib/i18n';
import { DISCORD_URL, GITHUB_URL } from '@/lib/links';
import { useCloudPrices, type Billing } from '@/lib/pricing';
import { cn } from '@/lib/utils';

type Plan = Omit<I18n['t']['pricing']['plans']['selfHosted'], 'cta'>;

interface PlanIcons {
    limits: [IconSvgElement, string][];
    features: [IconSvgElement, string][];
}

const SERVER_LIMITS: PlanIcons['limits'] = [
    [ServerStack01Icon, 'text-yellow-500'],
    [Refresh01Icon, 'text-yellow-500'],
    [Database01Icon, 'text-violet-500'],
    [LicenseIcon, 'text-teal-500'],
];

const ICONS: Record<'selfHosted' | 'cloud', PlanIcons> = {
    selfHosted: {
        limits: SERVER_LIMITS,
        features: [
            [PackageIcon, 'text-teal-500'],
            [Download04Icon, 'text-violet-500'],
            [CodeIcon, 'text-yellow-500'],
        ],
    },
    cloud: {
        limits: SERVER_LIMITS,
        features: [
            [SparklesIcon, 'text-yellow-500'],
            [Database01Icon, 'text-violet-500'],
            [Refresh01Icon, 'text-teal-500'],
        ],
    },
};

const ctaBase =
    'flex w-full items-center justify-center gap-2 rounded-lg px-3 py-2 text-sm font-medium motion-safe:active:scale-[0.99]';
const ctaSecondary =
    'bg-neutral-100 text-neutral-950 hover:brightness-95 dark:bg-neutral-800 dark:text-neutral-50 dark:hover:brightness-125';
const ctaPrimary =
    'bg-neutral-950 text-white hover:brightness-125 dark:bg-neutral-50 dark:text-neutral-950 dark:hover:brightness-95';

export default function Pricing() {
    const { name, billing: plan } = usePage().props;
    const billingEnabled = plan.enabled;
    const { t, format } = useI18n();
    const p = t.pricing;
    const prices = useCloudPrices();
    const [billing, setBilling] = useState<Billing>('monthly');
    const cloud = { ...p.plans.cloud, price: prices[billing], period: p.plans.cloud[billing] };

    return (
        <MarketingLayout title={p.title} description={format(p.description, { name })}>
            <div className="mx-auto w-full max-w-4xl px-6 pt-10 pb-20 sm:px-8 sm:pt-16">
                <div className="flex w-full flex-col gap-8">
                    <div className="flex flex-wrap items-end justify-between gap-4">
                        <div className="flex flex-col gap-2">
                            <h1 className="text-[2rem] leading-none font-semibold tracking-[-0.06em]">{p.title}</h1>
                            <p className="text-sm text-muted-foreground">{p.intro}</p>
                        </div>
                        <div className="flex items-center gap-2">
                            <SegmentedControl<Billing>
                                aria-label={p.billing.label}
                                size="sm"
                                value={billing}
                                onChange={setBilling}
                                options={[
                                    { value: 'monthly', label: p.billing.monthly },
                                    { value: 'annually', label: p.billing.annually },
                                ]}
                            />
                            <span className="rounded-full bg-emerald-500/10 px-2 py-0.5 text-[11.5px] font-medium text-emerald-700 dark:text-emerald-400">
                                {format(p.billing.save, { percent: prices.saving })}
                            </span>
                        </div>
                    </div>

                    <div className="@container">
                        <div className="grid grid-cols-1 items-stretch gap-4 @min-[40rem]:grid-cols-2">
                            <PlanCard id="self-hosted" plan={p.plans.selfHosted} icons={ICONS.selfHosted}>
                                <a href={GITHUB_URL} className={cn(ctaBase, ctaSecondary)}>
                                    {p.plans.selfHosted.cta}
                                </a>
                            </PlanCard>
                            <PlanCard
                                id="cloud"
                                plan={cloud}
                                icons={ICONS.cloud}
                                badge={billingEnabled ? undefined : p.popular}
                            >
                                {billingEnabled ? (
                                    <CloudCheckout interval={billing} />
                                ) : (
                                    <a href={DISCORD_URL} className={cn(ctaBase, ctaPrimary)}>
                                        <DiscordLogo className="size-4" />
                                        {p.plans.cloud.cta}
                                    </a>
                                )}
                            </PlanCard>
                        </div>
                    </div>

                    <div className="flex flex-col items-center gap-1 text-center text-sm text-pretty text-muted-foreground">
                        <p>{p.included}</p>
                        <p>
                            {p.question}{' '}
                            <a href={DISCORD_URL} className="text-link">
                                {p.askOnDiscord}
                            </a>
                            .
                        </p>
                    </div>

                    <Faq
                        title={p.faqTitle}
                        items={p.faq.map((item) => ({
                            question: item.question,
                            answer: format(item.answer, { name, ...prices }),
                        }))}
                    />
                </div>
            </div>
        </MarketingLayout>
    );
}

/**
 * Cloud's button when this server sells it: signed-in readers go straight to
 * Stripe Checkout, others create an account first.
 */
function CloudCheckout({ interval }: { interval: Billing }) {
    const { auth, billing } = usePage().props;
    const { t } = useI18n();
    const [pending, setPending] = useState(false);

    if (!auth.user) {
        return (
            <Link href="/register" className={cn(ctaBase, ctaPrimary)}>
                {t.pricing.subscribe}
            </Link>
        );
    }
    if (billing.paid) {
        return (
            <Link href="/settings/billing" className={cn(ctaBase, ctaSecondary)}>
                {t.app.billing.manage}
            </Link>
        );
    }

    return (
        <button
            type="button"
            disabled={pending}
            className={cn(ctaBase, ctaPrimary, 'disabled:opacity-70')}
            onClick={() => {
                setPending(true);
                router.post('/billing/checkout', { interval }, { onFinish: () => setPending(false) });
            }}
        >
            {pending && <Spinner />}
            {t.pricing.subscribe}
        </button>
    );
}

function PlanCard({
    id,
    plan,
    icons,
    badge,
    children,
}: {
    id: string;
    plan: Plan;
    icons: PlanIcons;
    badge?: string;
    children: React.ReactNode;
}) {
    return (
        <article
            id={id}
            className="flex h-full scroll-mt-20 flex-col justify-between gap-6 rounded-xl border border-neutral-950/10 bg-white p-4 dark:border-white/8 dark:bg-neutral-900 dark:inset-ring dark:inset-ring-white/5"
        >
            <div className="flex flex-col gap-6">
                <div className="flex flex-col gap-4">
                    <div className="flex min-h-6 items-center justify-between gap-3 text-sm font-medium">
                        <h2 className="flex items-center gap-2">
                            <span className="size-2 shrink-0 rounded-full bg-yellow-400" aria-hidden="true" />
                            {plan.name}
                        </h2>
                        {badge && (
                            <p className="rounded-full bg-yellow-400 px-2 py-1 text-[0.6875rem]/4 font-medium text-yellow-950">
                                {badge}
                            </p>
                        )}
                    </div>
                    <div className="flex flex-wrap items-end gap-x-1.5">
                        <p className="text-3xl font-semibold tracking-tight">{plan.price}</p>
                        {plan.period && <p className="pb-0.5 text-sm text-muted-foreground">{plan.period}</p>}
                    </div>
                </div>

                <dl className="flex flex-col gap-3">
                    {plan.limits.map(({ label, value }, index) => {
                        const [icon, color] = icons.limits[index] ?? [ServerStack01Icon, ''];
                        return (
                            <div
                                key={label}
                                className="grid grid-cols-[1rem_minmax(0,1fr)_auto] items-center gap-x-2.5 text-[0.8125rem]/5"
                            >
                                <HugeiconsIcon icon={icon} className={cn('size-4 shrink-0', color)} strokeWidth={1.5} />
                                <div className="flex min-w-0 items-center gap-2">
                                    <dt className="shrink-0">{label}</dt>
                                    <span
                                        className="min-w-3 grow border-b border-dotted border-neutral-950/15 dark:border-white/12"
                                        aria-hidden="true"
                                    />
                                </div>
                                <dd className="shrink-0 text-right text-muted-foreground">{value}</dd>
                            </div>
                        );
                    })}
                </dl>

                <div className="h-px bg-neutral-950/10 dark:bg-white/8" />

                <div className="flex flex-col gap-2.5">
                    <p className="text-[0.8125rem]/5 text-muted-foreground">{plan.featuresIntro}</p>
                    <ul role="list" className="flex flex-col gap-2">
                        {plan.features.map((feature, index) => {
                            const [icon, color] = icons.features[index] ?? [SparklesIcon, ''];
                            return (
                                <li
                                    key={feature}
                                    className="grid grid-cols-[1rem_minmax(0,1fr)] items-center gap-x-2.5 text-[0.8125rem]/5"
                                >
                                    <HugeiconsIcon
                                        icon={icon}
                                        className={cn('size-4 shrink-0', color)}
                                        strokeWidth={1.5}
                                    />
                                    {feature}
                                </li>
                            );
                        })}
                    </ul>
                </div>
            </div>

            <div>{children}</div>
        </article>
    );
}
