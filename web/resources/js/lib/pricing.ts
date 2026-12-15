import { usePage } from '@inertiajs/react';

import { useI18n } from '@/lib/i18n';
import type { Price } from '@/types/inertia';

export type Billing = 'monthly' | 'annually';

/** Shown when billing is off or Stripe can't be reached: 12 € and 100 €, in cents. */
export const CLOUD_PRICES: Record<Billing, Price> = {
    monthly: { amount: 1200, currency: 'EUR' },
    annually: { amount: 10000, currency: 'EUR' },
};

/** Stripe counts in the currency's smallest unit: cents, or whole yen. */
function major({ amount, currency }: Price): number {
    const digits =
        new Intl.NumberFormat('en', { style: 'currency', currency }).resolvedOptions().maximumFractionDigits ?? 2;

    return amount / 10 ** digits;
}

/** The cloud prices in the reader's locale, and what paying yearly saves. */
export function useCloudPrices() {
    const { tag } = useI18n();
    const prices = usePage().props.billing.prices ?? CLOUD_PRICES;

    const format = (price: Price) => {
        const value = major(price);

        return new Intl.NumberFormat(tag, {
            style: 'currency',
            currency: price.currency,
            maximumFractionDigits: Number.isInteger(value) ? 0 : 2,
        }).format(value);
    };
    const percent = new Intl.NumberFormat(tag, { style: 'percent' });

    return {
        monthly: format(prices.monthly),
        annually: format(prices.annually),
        saving: percent.format(1 - major(prices.annually) / (major(prices.monthly) * 12)),
    };
}
