import { ArrowRight01Icon, Cancel01Icon, Menu01Icon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { Link, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import { AppLogo } from '@/components/app-logo';
import { DiscordLogo } from '@/components/discord-logo';
import { useDocsStrings } from '@/components/docs/strings';
import { GithubLogo } from '@/components/github-logo';
import { LanguageSwitcher } from '@/components/language-switcher';
import { ThemeSwitcher } from '@/components/theme-switcher';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { useI18n } from '@/lib/i18n';
import { DISCORD_URL, GITHUB_URL } from '@/lib/links';
import { capitalize, useLocalePath } from '@/lib/seo';
import { cn } from '@/lib/utils';

interface MarketingLayoutProps {
    children: ReactNode;
}

const smallCta =
    'inline-flex h-9 items-center justify-center gap-1.5 rounded-lg bg-[linear-gradient(#fde047,#facc15)] px-3.5 text-sm font-semibold text-yellow-950 shadow-[0_0_0_1px_#ca8a04,inset_0_1px_0_rgb(255_255_255/0.45)] transition-[filter] hover:brightness-[1.04]';

/**
 * Public pages: a sticky header, the page, and a site footer. Their titles and
 * descriptions come from the server (head.Merge), so search engines read them.
 */
export default function MarketingLayout({ children }: MarketingLayoutProps) {
    return (
        <>
            <div className="flex min-h-svh flex-col overflow-x-clip selection:bg-yellow-300/50 dark:selection:bg-yellow-400/30">
                <SiteHeader />
                <main className="flex flex-1 flex-col">{children}</main>
                <SiteFooter />
            </div>
        </>
    );
}

function SiteHeader() {
    const { auth } = usePage().props;
    const path = usePage().url.split(/[?#]/)[0];
    const { t } = useI18n();
    const { docs } = useDocsStrings();
    const lp = useLocalePath();
    const [open, setOpen] = useState(false);

    const links = [
        { label: t.nav.features, href: lp('/#features') },
        { label: t.nav.roadmap, href: lp('/#roadmap') },
        { label: t.nav.pricing, href: lp('/pricing') },
        { label: t.nav.languages, href: lp('/learn') },
        { label: docs, href: lp('/docs') },
        { label: t.nav.github, href: GITHUB_URL },
    ];

    const actions = auth.user ? (
        <Button variant="ghost" render={<Link href="/dashboard" />} nativeButton={false}>
            {t.nav.goToDashboard}
            <HugeiconsIcon icon={ArrowRight01Icon} data-icon="inline-end" />
        </Button>
    ) : (
        <>
            <Link href="/login" className="rounded-lg px-3 py-2 text-sm font-medium hover:bg-muted">
                {t.nav.signIn}
            </Link>
            {auth.registration && (
                <Link href="/register" className={cn(smallCta, 'group')}>
                    {t.nav.getStarted}
                    <HugeiconsIcon
                        icon={ArrowRight01Icon}
                        className="size-4 transition-transform group-hover:translate-x-0.5"
                    />
                </Link>
            )}
        </>
    );

    return (
        <header className="sticky top-0 z-50 border-b border-foreground/[0.06] bg-background/80 backdrop-blur-lg">
            <div className="mx-auto flex h-14 max-w-6xl items-center gap-6 px-6 sm:px-10">
                <Link href={lp('/')}>
                    <AppLogo />
                </Link>

                <nav aria-label={t.nav.label} className="hidden items-center gap-1 md:flex">
                    {links.map((link) => (
                        <a
                            key={link.href}
                            href={link.href}
                            aria-current={
                                link.href === path || (link.href.startsWith('/') && path.startsWith(link.href + '/'))
                                    ? 'page'
                                    : undefined
                            }
                            className="rounded-lg px-2.5 py-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground aria-[current=page]:text-foreground"
                        >
                            {link.label}
                        </a>
                    ))}
                </nav>

                <div className="ml-auto hidden items-center gap-2 md:flex">
                    <ThemeSwitcher />
                    {actions}
                </div>

                <button
                    type="button"
                    className="ml-auto rounded-md p-1.5 hover:bg-muted md:hidden"
                    aria-expanded={open}
                    aria-label={open ? t.nav.closeMenu : t.nav.openMenu}
                    onClick={() => setOpen(!open)}
                >
                    <HugeiconsIcon icon={open ? Cancel01Icon : Menu01Icon} className="size-5" />
                </button>
            </div>

            <div className={cn('border-t border-foreground/[0.06] px-6 py-4 md:hidden', !open && 'hidden')}>
                <nav aria-label={t.nav.label} className="flex flex-col gap-1">
                    {links.map((link) => (
                        <a
                            key={link.href}
                            href={link.href}
                            onClick={() => setOpen(false)}
                            className="rounded-lg px-2 py-2 text-sm hover:bg-muted"
                        >
                            {link.label}
                        </a>
                    ))}
                </nav>
                <div className="mt-3 flex items-center justify-between gap-2 border-t border-foreground/[0.06] pt-3">
                    <ThemeSwitcher />
                    <div className="flex items-center gap-2">{actions}</div>
                </div>
            </div>
        </header>
    );
}

function SiteFooter() {
    const { t, tag } = useI18n();
    const { docs } = useDocsStrings();
    const { languages } = usePage().props;
    const lp = useLocalePath();
    const popular = ['es', 'fr', 'de', 'it', 'pt', 'ja', 'zh', 'ko', 'ru', 'ar'];
    const names = new Intl.DisplayNames([tag], { type: 'language' });

    const columns: { title: string; links: { label: string; href: string; icon?: ReactNode }[] }[] = [
        {
            title: t.footer.product,
            links: [
                { label: t.nav.features, href: lp('/#features') },
                { label: t.nav.roadmap, href: lp('/#roadmap') },
                { label: t.nav.pricing, href: lp('/pricing') },
                { label: docs, href: lp('/docs') },
                { label: 'llms.txt', href: '/llms.txt' },
            ],
        },
        {
            title: t.footer.learn,
            links: [
                ...languages
                    .filter((language) => popular.includes(language.code))
                    .sort((a, b) => popular.indexOf(a.code) - popular.indexOf(b.code))
                    .map((language) => ({
                        label: capitalize(names.of(language.code) ?? language.name, tag),
                        href: lp(`/learn/${language.name.toLowerCase()}`),
                    })),
                { label: t.footer.allLanguages, href: lp('/learn') },
            ],
        },
        {
            title: t.footer.community,
            links: [
                {
                    label: t.footer.discord,
                    href: DISCORD_URL,
                    icon: <DiscordLogo className="size-4 text-[#5865F2]" />,
                },
                { label: t.footer.github, href: GITHUB_URL, icon: <GithubLogo className="size-4" /> },
            ],
        },
    ];

    return (
        <footer className="border-t border-foreground/[0.06]">
            <div className="mx-auto grid max-w-6xl gap-10 border-x border-foreground/[0.06] px-6 py-12 sm:px-10 md:grid-cols-[1fr_auto_auto_auto] md:gap-20">
                <div className="flex flex-col gap-3">
                    <Link href={lp('/')} className="w-fit">
                        <AppLogo />
                    </Link>
                    <p className="max-w-xs text-sm text-muted-foreground">{t.footer.tagline}</p>
                    <div className="mt-1 flex items-center gap-2">
                        <Tooltip>
                            <TooltipTrigger
                                render={
                                    <a
                                        href={GITHUB_URL}
                                        aria-label={t.footer.github}
                                        className="grid size-8 place-items-center rounded-lg text-muted-foreground ring-1 ring-foreground/[0.08] transition-colors hover:text-foreground"
                                    />
                                }
                            >
                                <GithubLogo className="size-4" />
                            </TooltipTrigger>
                            <TooltipContent>{t.footer.github}</TooltipContent>
                        </Tooltip>
                        <Tooltip>
                            <TooltipTrigger
                                render={
                                    <a
                                        href={DISCORD_URL}
                                        aria-label={t.footer.discord}
                                        className="grid size-8 place-items-center rounded-lg text-muted-foreground ring-1 ring-foreground/[0.08] transition-colors hover:text-[#5865F2]"
                                    />
                                }
                            >
                                <DiscordLogo className="size-4" />
                            </TooltipTrigger>
                            <TooltipContent>{t.footer.discord}</TooltipContent>
                        </Tooltip>
                    </div>
                </div>

                {columns.map((column) => (
                    <div key={column.title} className="flex flex-col gap-3 text-sm">
                        <h2 className="font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
                            {column.title}
                        </h2>
                        <ul className="flex flex-col gap-2">
                            {column.links.map((link) => (
                                <li key={link.href}>
                                    <a
                                        href={link.href}
                                        className="inline-flex items-center gap-2 text-foreground/80 hover:text-foreground"
                                    >
                                        {link.icon}
                                        {link.label}
                                    </a>
                                </li>
                            ))}
                        </ul>
                    </div>
                ))}
            </div>

            <div className="border-t border-foreground/[0.06]">
                <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 border-x border-foreground/[0.06] px-6 py-5 text-[13px] text-muted-foreground sm:px-10">
                    <p>{t.footer.license}</p>
                    <div className="flex items-center gap-3">
                        <LanguageSwitcher />
                        <ThemeSwitcher />
                    </div>
                </div>
            </div>
        </footer>
    );
}
