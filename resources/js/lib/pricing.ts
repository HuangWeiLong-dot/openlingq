import { useI18n } from '@/lib/i18n';

export type Billing = 'monthly' | 'annually';

/** Cloud prices, in euros. */
export const CLOUD_PRICES: Record<Billing, number> = { monthly: 12, annually: 100 };

/** The cloud prices in the reader's locale, and what paying yearly saves. */
export function useCloudPrices() {
    const { tag } = useI18n();
    const euros = new Intl.NumberFormat(tag, { style: 'currency', currency: 'EUR', maximumFractionDigits: 0 });
    const percent = new Intl.NumberFormat(tag, { style: 'percent' });

    return {
        monthly: euros.format(CLOUD_PRICES.monthly),
        annually: euros.format(CLOUD_PRICES.annually),
        saving: percent.format(1 - CLOUD_PRICES.annually / (CLOUD_PRICES.monthly * 12)),
    };
}
