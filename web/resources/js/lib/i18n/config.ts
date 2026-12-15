/**
 * Interface languages. The server picks the locale (i18n/i18n.go): the
 * visitor's choice, saved in a cookie by the language switcher, else their
 * browser's Accept-Language, else English. URLs stay the same in every
 * language.
 *
 * To add a language: add it to i18n/i18n.go (with its server messages), add
 * it here, and add dictionaries/<code>.ts, typed against the English one so a
 * missing key fails `npm run types:check`.
 */
export const LOCALES = ['en', 'fr', 'es'] as const;
export type Locale = (typeof LOCALES)[number];
export const DEFAULT_LOCALE: Locale = 'en';

/** Each language's own name, and its BCP 47 tag for Intl. */
export const LOCALE_INFO: Record<Locale, { name: string; tag: string }> = {
    en: { name: 'English', tag: 'en-US' },
    fr: { name: 'Français', tag: 'fr-FR' },
    es: { name: 'Español', tag: 'es-ES' },
};

export function isLocale(value: unknown): value is Locale {
    return typeof value === 'string' && (LOCALES as readonly string[]).includes(value);
}
