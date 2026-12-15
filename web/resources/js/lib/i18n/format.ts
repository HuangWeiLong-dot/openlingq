import { LOCALE_INFO, type Locale } from '@/lib/i18n/config';

type Values = Record<string, string | number>;

/** A message with {placeholders}: format('Hi {name}', { name: 'Ana' }). */
export function format(message: string, values: Values = {}): string {
    return message.replace(/\{(\w+)\}/g, (match, key: string) => (key in values ? String(values[key]) : match));
}

/** Plural forms of a message, picked with the locale's plural rules. */
export interface Plural {
    one: string;
    other: string;
    zero?: string;
}

export function plural(locale: Locale, forms: Plural, count: number, values: Values = {}): string {
    const tag = LOCALE_INFO[locale].tag;
    const rule = count === 0 && forms.zero !== undefined ? 'zero' : new Intl.PluralRules(tag).select(count);
    const message = rule === 'zero' && forms.zero !== undefined ? forms.zero : rule === 'one' ? forms.one : forms.other;

    return format(message, { count: new Intl.NumberFormat(tag).format(count), ...values });
}
