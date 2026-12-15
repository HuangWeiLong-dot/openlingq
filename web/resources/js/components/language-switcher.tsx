import { router, usePage } from '@inertiajs/react';
import { ArrowUp01Icon, TranslateIcon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { useState } from 'react';

import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuLabel,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    DropdownMenuSub,
    DropdownMenuSubContent,
    DropdownMenuSubTrigger,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Spinner } from '@/components/ui/spinner';
import { useI18n } from '@/lib/i18n';
import { LOCALES, LOCALE_INFO, isLocale, type Locale } from '@/lib/i18n/config';

/**
 * Save the choice (a cookie, set by POST /locale), then reload the page's
 * props in that language. The new language shows at once while it saves.
 * Public pages have an address per language (/fr/pricing), so there the
 * switcher then goes to the page's address in the new language.
 */
function useSwitchLocale() {
    const { locale } = useI18n();
    const alternates = usePage().props.seo?.alternates;
    const [pending, setPending] = useState<Locale | null>(null);

    function choose(next: unknown) {
        if (!isLocale(next) || next === locale) {
            return;
        }
        setPending(next);
        const target = alternates?.[next];
        router.post(
            '/locale',
            { locale: next },
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: () => {
                    if (target) {
                        router.visit(target + window.location.hash, { preserveScroll: true });
                    }
                },
                onFinish: () => setPending(null),
            },
        );
    }

    return { shown: pending ?? locale, pending: pending !== null, choose };
}

function LocaleItems({ shown, choose }: { shown: Locale; choose: (next: unknown) => void }) {
    return (
        <DropdownMenuRadioGroup value={shown} onValueChange={choose}>
            {LOCALES.map((locale) => (
                <DropdownMenuRadioItem
                    key={locale}
                    value={locale}
                    lang={locale}
                    closeOnClick
                    className="cursor-pointer"
                >
                    {LOCALE_INFO[locale].name}
                </DropdownMenuRadioItem>
            ))}
        </DropdownMenuRadioGroup>
    );
}

/** For visitors who aren't signed in; signed-in users use their account menu (LanguageSubmenu). */
export function LanguageSwitcher() {
    const { t, format } = useI18n();
    const { shown, pending, choose } = useSwitchLocale();

    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                aria-label={format(t.language.current, { name: LOCALE_INFO[shown].name })}
                className="-mx-1.5 inline-flex h-7 cursor-pointer items-center gap-1.5 rounded-md px-1.5 text-xs text-muted-foreground transition-colors outline-none hover:bg-foreground/5 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 data-popup-open:text-foreground"
            >
                {pending ? (
                    <Spinner size={14} />
                ) : (
                    <HugeiconsIcon icon={TranslateIcon} className="size-3.5" aria-hidden="true" />
                )}
                {LOCALE_INFO[shown].name}
                <HugeiconsIcon
                    icon={ArrowUp01Icon}
                    className="size-3 opacity-60"
                    strokeWidth={2.5}
                    aria-hidden="true"
                />
            </DropdownMenuTrigger>
            <DropdownMenuContent side="top" align="start" sideOffset={6} className="w-48">
                <DropdownMenuGroup>
                    <DropdownMenuLabel className="px-1.5 py-1 text-xs">{t.language.choose}</DropdownMenuLabel>
                    <LocaleItems shown={shown} choose={choose} />
                </DropdownMenuGroup>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

/** The same choice as a submenu, for the signed-in user's menu. */
export function LanguageSubmenu() {
    const { t } = useI18n();
    const { shown, pending, choose } = useSwitchLocale();

    return (
        <DropdownMenuSub>
            <DropdownMenuSubTrigger className="cursor-pointer">
                {pending ? <Spinner /> : <HugeiconsIcon icon={TranslateIcon} aria-hidden="true" />}
                {t.userMenu.language}
                <span className="ms-auto text-xs text-muted-foreground">{LOCALE_INFO[shown].name}</span>
            </DropdownMenuSubTrigger>
            <DropdownMenuSubContent className="w-52">
                <LocaleItems shown={shown} choose={choose} />
            </DropdownMenuSubContent>
        </DropdownMenuSub>
    );
}
