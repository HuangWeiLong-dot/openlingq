import { usePage } from '@inertiajs/react';
import { useMemo } from 'react';

import { DEFAULT_LOCALE, LOCALE_INFO, isLocale, type Locale } from '@/lib/i18n/config';
import en, { type Dictionary } from '@/lib/i18n/dictionaries/en';
import es from '@/lib/i18n/dictionaries/es';
import fr from '@/lib/i18n/dictionaries/fr';
import { format, plural, type Plural } from '@/lib/i18n/format';

export const DICTIONARIES: Record<Locale, Dictionary> = { en, fr, es };

/**
 * Everything a component needs to speak the visitor's language:
 *   i18n.t.login.title                           a message
 *   i18n.format(i18n.t.dashboard.welcome, { name }) with placeholders
 *   i18n.plural(i18n.t.some.count, 3)            with plural forms
 *   i18n.date(value), i18n.number(n), i18n.list(items)  formatted for the locale
 */
export function makeI18n(locale: Locale) {
    const tag = LOCALE_INFO[locale].tag;

    return {
        locale,
        tag,
        t: DICTIONARIES[locale],
        format,
        plural: (forms: Plural, count: number, values?: Record<string, string | number>) =>
            plural(locale, forms, count, values),
        date: (value: Date | string, style: 'medium' | 'long' | Intl.DateTimeFormatOptions = 'medium') =>
            new Intl.DateTimeFormat(tag, typeof style === 'string' ? { dateStyle: style } : style).format(
                new Date(value),
            ),
        number: (value: number) => new Intl.NumberFormat(tag).format(value),
        list: (items: string[]) => new Intl.ListFormat(tag, { style: 'long', type: 'conjunction' }).format(items),
    };
}

export type I18n = ReturnType<typeof makeI18n>;

/** The interface language of the current page, from the shared `locale` prop. */
export function useI18n(): I18n {
    const { locale } = usePage().props;
    const current = isLocale(locale) ? locale : DEFAULT_LOCALE;

    return useMemo(() => makeI18n(current), [current]);
}

/** A language's name in the interface language: "Espagnol" in French. */
export function useLanguageName() {
    const { tag } = useI18n();

    return (code: string, fallback: string) => {
        try {
            const name = new Intl.DisplayNames([tag], { type: 'language' }).of(code) ?? fallback;

            return name.charAt(0).toLocaleUpperCase(tag) + name.slice(1);
        } catch {
            return fallback;
        }
    };
}
