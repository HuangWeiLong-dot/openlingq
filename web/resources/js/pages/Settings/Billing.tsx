import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import {
    CheckIcon,
    CircleCheckIcon,
    CreditCardIcon,
    SparklesIcon,
    TriangleAlertIcon,
    WalletIcon,
} from '@/components/icons';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { InsetCard } from '@/components/ui/inset-card';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import { useI18n } from '@/lib/i18n';
import { useCloudPrices, type Billing as Interval } from '@/lib/pricing';
import { cn } from '@/lib/utils';

interface Subscription {
    status:
        | 'none'
        | 'active'
        | 'trialing'
        | 'past_due'
        | 'canceled'
        | 'unpaid'
        | 'incomplete'
        | 'incomplete_expired'
        | 'paused';
    interval: 'month' | 'year' | null;
    current_period_end: string | null;
    cancel_at_period_end: boolean;
    card_brand: string | null;
    card_last4: string | null;
}

interface Props {
    subscription: Subscription;
    paid: boolean;
    customer: boolean;
}

type PlanId = 'free' | Interval;

/** Posts to the server, which answers with a redirect to Stripe. */
function useStripeRedirect() {
    const [pending, setPending] = useState<string | null>(null);

    return {
        pending,
        go(key: string, url: string, data: Record<string, string> = {}) {
            setPending(key);
            router.post(url, data, { onFinish: () => setPending(null) });
        },
    };
}

export default function Billing({ subscription, paid, customer }: Props) {
    const { t, format, date } = useI18n();
    const b = t.app.billing;
    const { flash } = usePage();
    const prices = useCloudPrices();
    const stripe = useStripeRedirect();

    const current: PlanId = paid ? (subscription.interval === 'year' ? 'annually' : 'monthly') : 'free';
    const ending = paid && subscription.cancel_at_period_end;
    const pastDue = subscription.status === 'past_due';
    const endDate = subscription.current_period_end ? date(subscription.current_period_end, 'long') : null;
    const statusLabel = ending ? b.statuses.canceling : (b.statuses[subscription.status] ?? subscription.status);

    const plans: { id: PlanId; name: string; price: string; period: string; rows: string[] }[] = [
        {
            id: 'free',
            name: b.plans.free.name,
            price: b.plans.free.price,
            period: b.plans.free.period,
            rows: b.plans.free.rows,
        },
        {
            id: 'monthly',
            name: b.plans.cloud.name,
            price: prices.monthly,
            period: b.perMonth,
            rows: b.plans.cloud.rows,
        },
        {
            id: 'annually',
            name: b.plans.cloud.name,
            price: prices.annually,
            period: b.perYear,
            rows: [format(b.save, { percent: prices.saving }), ...b.plans.cloud.rows],
        },
    ];

    function action(id: PlanId) {
        if (id === current) {
            return <Note>{b.currentPlan}</Note>;
        }
        if (paid) {
            // Switching or cancelling happens in Stripe's portal, which prorates.
            return (
                <Button
                    variant="outline"
                    className="w-full"
                    disabled={stripe.pending !== null}
                    onClick={() => stripe.go(id, '/billing/portal')}
                >
                    {stripe.pending === id ? (
                        <Spinner data-icon="inline-start" />
                    ) : (
                        <WalletIcon data-icon="inline-start" />
                    )}
                    {id === 'free' ? b.cancelInPortal : b.switchInPortal}
                </Button>
            );
        }
        if (id === 'free') {
            return <Note>{b.currentPlan}</Note>;
        }

        return (
            <Button
                className="w-full"
                variant={id === 'annually' ? 'default' : 'outline'}
                disabled={stripe.pending !== null}
                onClick={() => stripe.go(id, '/billing/checkout', { interval: id })}
            >
                {stripe.pending === id ? (
                    <Spinner data-icon="inline-start" />
                ) : (
                    <SparklesIcon data-icon="inline-start" />
                )}
                {format(b.subscribe, { price: plans.find((p) => p.id === id)!.price })}
            </Button>
        );
    }

    return (
        <AppLayout title={b.title}>
            <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
                {typeof flash.error === 'string' && (
                    <Alert variant="destructive">
                        <TriangleAlertIcon />
                        <AlertDescription>{flash.error}</AlertDescription>
                    </Alert>
                )}
                {flash.subscribed === true && (
                    <Alert>
                        <CircleCheckIcon className="text-emerald-600" />
                        <AlertDescription>{b.thanks}</AlertDescription>
                    </Alert>
                )}

                <InsetCard
                    title={b.plan}
                    description={b.planDescription}
                    action={
                        subscription.status !== 'none' && (
                            <Badge variant={pastDue ? 'destructive' : 'secondary'}>{statusLabel}</Badge>
                        )
                    }
                    footer={
                        <>
                            <span className="flex items-center gap-1.5">
                                {subscription.card_last4 ? (
                                    <>
                                        <CreditCardIcon className="size-3.5" />
                                        {format(b.card, {
                                            brand: subscription.card_brand ?? '',
                                            last4: subscription.card_last4,
                                        })}
                                    </>
                                ) : (
                                    b.noCard
                                )}
                            </span>
                            {customer && (
                                <Button
                                    variant="outline"
                                    size="sm"
                                    disabled={stripe.pending !== null}
                                    onClick={() => stripe.go('portal', '/billing/portal')}
                                >
                                    {stripe.pending === 'portal' ? (
                                        <Spinner data-icon="inline-start" />
                                    ) : (
                                        <WalletIcon data-icon="inline-start" />
                                    )}
                                    {b.manage}
                                </Button>
                            )}
                        </>
                    }
                >
                    <div>
                        <p className="text-2xl font-semibold tracking-tight">
                            {paid ? b.plans.cloud.name : b.plans.free.name}
                            {paid && (
                                <span className="ms-2 text-base font-normal text-muted-foreground">
                                    {current === 'annually'
                                        ? `${prices.annually} ${b.perYear}`
                                        : `${prices.monthly} ${b.perMonth}`}
                                </span>
                            )}
                        </p>
                        <p className="mt-1 text-sm text-muted-foreground">
                            {pastDue
                                ? b.pastDue
                                : paid && endDate
                                  ? format(ending ? b.ends : b.renews, { date: endDate })
                                  : b.freeDescription}
                        </p>
                    </div>
                </InsetCard>

                <section aria-labelledby="change-plan" className="mt-4 flex flex-col gap-4">
                    <div className="flex flex-col gap-1">
                        <h2 id="change-plan" className="text-base font-medium">
                            {paid ? b.changePlan : b.choosePlan}
                        </h2>
                        <p className="text-sm text-muted-foreground">{b.changePlanDescription}</p>
                    </div>

                    <div className="@container">
                        <div className="grid grid-cols-1 gap-4 @min-[44rem]:grid-cols-3">
                            {plans.map((plan) => {
                                const isCurrent = plan.id === current;

                                return (
                                    <article
                                        key={plan.id}
                                        className={cn(
                                            'flex flex-col justify-between gap-6 rounded-xl bg-card p-4 text-sm ring-1 ring-foreground/[0.08] dark:bg-white/[0.04]',
                                            isCurrent && 'ring-2 ring-yellow-400',
                                        )}
                                    >
                                        <div className="flex flex-col gap-4">
                                            <div className="flex min-h-6 items-center justify-between gap-3">
                                                <h3 className="flex items-center gap-2 font-medium">
                                                    <span
                                                        className={cn(
                                                            'size-2 rounded-full',
                                                            plan.id === 'free' ? 'bg-neutral-400' : 'bg-yellow-400',
                                                        )}
                                                        aria-hidden="true"
                                                    />
                                                    {plan.name}
                                                    {plan.id !== 'free' && (
                                                        <span className="text-muted-foreground">
                                                            · {plan.id === 'annually' ? b.yearly : b.monthly}
                                                        </span>
                                                    )}
                                                </h3>
                                                {isCurrent && (
                                                    <span className="rounded-full bg-yellow-400 px-2 py-0.5 text-[11px] font-medium text-yellow-950">
                                                        {b.currentPlan}
                                                    </span>
                                                )}
                                            </div>
                                            <p className="flex items-end gap-1.5">
                                                <span className="text-3xl font-semibold tracking-tight tabular-nums">
                                                    {plan.price}
                                                </span>
                                                <span className="pb-0.5 text-muted-foreground">{plan.period}</span>
                                            </p>
                                            <ul className="flex flex-col gap-2.5">
                                                {plan.rows.map((row) => (
                                                    <li key={row} className="flex items-start gap-2 text-[13px]">
                                                        <CheckIcon className="mt-0.5 size-3.5 shrink-0 text-yellow-600 dark:text-yellow-400" />
                                                        {row}
                                                    </li>
                                                ))}
                                            </ul>
                                        </div>
                                        <div>{action(plan.id)}</div>
                                    </article>
                                );
                            })}
                        </div>
                    </div>

                    <p className="text-xs text-muted-foreground">{b.note}</p>
                </section>
            </div>
        </AppLayout>
    );
}

function Note({ children }: { children: React.ReactNode }) {
    return (
        <p className="flex min-h-8 items-center justify-center rounded-lg bg-muted px-3 text-center text-xs text-muted-foreground">
            {children}
        </p>
    );
}
