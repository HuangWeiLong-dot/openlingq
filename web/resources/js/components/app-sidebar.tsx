import { HelpCircleIcon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import {
    BookOpenTextIcon,
    BotIcon,
    ChevronsUpDownIcon,
    CheckIcon,
    DashboardSquareIcon,
    DownloadIcon,
    HouseIcon,
    RouteIcon,
    LockIcon,
    LibraryIcon,
    LogOutIcon,
    PlusIcon,
    RepeatIcon,
    UsersIcon,
    WalletIcon,
} from '@/components/icons';

import { AppLogo } from '@/components/app-logo';
import { DiscordLogo as DiscordIcon } from '@/components/discord-logo';
import { useDocsStrings } from '@/components/docs/strings';
import { FaceAvatar } from '@/components/face-avatar';
import { GithubLogo } from '@/components/github-logo';
import { LanguageSubmenu } from '@/components/language-switcher';
import { ThemeSwitcher } from '@/components/theme-switcher';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupContent,
    SidebarGroupLabel,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuBadge,
    SidebarMenuButton,
    SidebarMenuItem,
    useSidebar,
} from '@/components/ui/sidebar';
import { useI18n, useLanguageName } from '@/lib/i18n';
import { cn } from '@/lib/utils';
import { GITHUB_URL } from '@/lib/links';
import type { User } from '@/types/inertia';

/** A nav icon on a small square of its own color, so each section is easy to spot. */
function Tinted({ icon: Icon, tint }: { icon: (props: { className?: string }) => ReactNode; tint: string }) {
    return (
        <span className={cn('-ml-0.5 flex size-6 shrink-0 items-center justify-center rounded-md', tint)}>
            <Icon className="size-3.5" />
        </span>
    );
}

function useIsActive() {
    const { url } = usePage();

    return (href: string) => url === href || url.startsWith(href + '/') || url.startsWith(href + '?');
}

export function AppSidebar() {
    const { auth, reviews, billing, discord } = usePage().props;
    const { t } = useI18n();
    const { docs } = useDocsStrings();
    const isActive = useIsActive();
    const user = auth.user;

    const learn = [
        {
            title: t.app.nav.dashboard,
            href: '/dashboard',
            icon: HouseIcon,
            tint: 'bg-amber-400/20 text-amber-700 dark:text-amber-300',
        },
        {
            title: t.app.nav.guided,
            href: '/guided',
            icon: RouteIcon,
            tint: 'bg-orange-400/20 text-orange-700 dark:text-orange-300',
        },
        {
            title: t.app.nav.library,
            href: '/lessons',
            icon: LibraryIcon,
            tint: 'bg-sky-400/20 text-sky-700 dark:text-sky-300',
        },
        {
            title: t.app.nav.import,
            href: '/lessons/create',
            icon: PlusIcon,
            tint: 'bg-emerald-400/20 text-emerald-700 dark:text-emerald-300',
        },
        {
            title: t.app.nav.vocabulary,
            href: '/vocabulary',
            icon: BookOpenTextIcon,
            tint: 'bg-violet-400/20 text-violet-700 dark:text-violet-300',
        },
        {
            title: t.app.nav.review,
            href: '/review',
            icon: RepeatIcon,
            badge: reviews.due,
            tint: 'bg-rose-400/20 text-rose-700 dark:text-rose-300',
        },
    ];
    const admin = [
        {
            title: t.app.nav.overview,
            href: '/admin',
            icon: DashboardSquareIcon,
            tint: 'bg-orange-400/20 text-orange-700 dark:text-orange-300',
        },
        {
            title: t.app.nav.users,
            href: '/admin/users',
            icon: UsersIcon,
            tint: 'bg-teal-400/20 text-teal-700 dark:text-teal-300',
        },
    ];
    const settings = [
        { title: t.app.nav.export, href: '/settings/export', icon: DownloadIcon },
        { title: t.app.nav.assistants, href: '/settings/tokens', icon: BotIcon },
        { title: t.app.nav.password, href: '/settings/password', icon: LockIcon },
        ...(billing.enabled ? [{ title: t.app.nav.billing, href: '/settings/billing', icon: WalletIcon }] : []),
        ...(discord.enabled ? [{ title: t.app.nav.discord, href: '/settings/discord', icon: DiscordIcon }] : []),
    ];

    return (
        <Sidebar variant="inset">
            <SidebarHeader>
                <SidebarMenu className="gap-2">
                    <SidebarMenuItem>
                        <SidebarMenuButton size="lg" render={<Link href="/dashboard" />}>
                            <AppLogo className="px-1 text-base" />
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                    <SidebarMenuItem>
                        <StudyLanguageSwitcher />
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarHeader>

            <SidebarContent>
                <SidebarGroup>
                    <SidebarGroupLabel>{t.app.nav.learn}</SidebarGroupLabel>
                    <SidebarMenu>
                        {learn.map((item) => (
                            <SidebarMenuItem key={item.href}>
                                <SidebarMenuButton
                                    isActive={
                                        item.href === '/lessons'
                                            ? isActive('/lessons') && !isActive('/lessons/create')
                                            : isActive(item.href)
                                    }
                                    tooltip={item.title}
                                    render={<Link href={item.href} />}
                                >
                                    <Tinted icon={item.icon} tint={item.tint} />
                                    <span>{item.title}</span>
                                </SidebarMenuButton>
                                {!!item.badge && <SidebarMenuBadge>{item.badge}</SidebarMenuBadge>}
                            </SidebarMenuItem>
                        ))}
                    </SidebarMenu>
                </SidebarGroup>

                {user?.is_admin && (
                    <SidebarGroup>
                        <SidebarGroupLabel>{t.app.nav.admin}</SidebarGroupLabel>
                        <SidebarMenu>
                            {admin.map((item) => (
                                <SidebarMenuItem key={item.href}>
                                    <SidebarMenuButton
                                        isActive={
                                            item.href === '/admin'
                                                ? isActive('/admin') && !isActive('/admin/users')
                                                : isActive(item.href)
                                        }
                                        tooltip={item.title}
                                        render={<Link href={item.href} />}
                                    >
                                        <Tinted icon={item.icon} tint={item.tint} />
                                        <span>{item.title}</span>
                                    </SidebarMenuButton>
                                </SidebarMenuItem>
                            ))}
                        </SidebarMenu>
                    </SidebarGroup>
                )}

                <SidebarGroup className="mt-auto">
                    <SidebarGroupContent>
                        <SidebarMenu>
                            {settings.map((item) => (
                                <SidebarMenuItem key={item.href}>
                                    <SidebarMenuButton
                                        size="sm"
                                        isActive={isActive(item.href)}
                                        render={<Link href={item.href} />}
                                    >
                                        <item.icon />
                                        <span>{item.title}</span>
                                    </SidebarMenuButton>
                                </SidebarMenuItem>
                            ))}
                            <SidebarMenuItem>
                                <SidebarMenuButton size="sm" render={<Link href="/docs" />}>
                                    <HugeiconsIcon icon={HelpCircleIcon} />
                                    <span>{docs}</span>
                                </SidebarMenuButton>
                            </SidebarMenuItem>
                            <SidebarMenuItem>
                                <SidebarMenuButton
                                    size="sm"
                                    render={<a href={GITHUB_URL} target="_blank" rel="noreferrer" />}
                                >
                                    {/* Pad the full-bleed mark to the ~20/24 optical size of the Hugeicons beside it. */}
                                    <GithubLogo viewBox="-10 -10 118 116" />
                                    <span>{t.app.nav.source}</span>
                                </SidebarMenuButton>
                            </SidebarMenuItem>
                        </SidebarMenu>
                    </SidebarGroupContent>
                </SidebarGroup>
            </SidebarContent>

            {user && (
                <SidebarFooter>
                    <NavUser user={user} />
                </SidebarFooter>
            )}
        </Sidebar>
    );
}

/** Picks the language being studied; every page shows that language's content. */
function StudyLanguageSwitcher() {
    const { auth, languages } = usePage().props;
    const languageName = useLanguageName();
    const { t } = useI18n();
    const { isMobile } = useSidebar();
    const current = languages.find((l) => l.code === auth.user?.study_language);

    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <SidebarMenuButton className="border bg-background shadow-xs data-popup-open:bg-sidebar-accent" />
                }
            >
                <span className="flex size-5 items-center justify-center rounded bg-sidebar-primary text-[10px] font-semibold text-sidebar-primary-foreground uppercase">
                    {current?.code ?? '?'}
                </span>
                <span className="truncate">
                    {current ? languageName(current.code, current.name) : t.app.chooseLanguage}
                </span>
                <ChevronsUpDownIcon className="ml-auto" />
            </DropdownMenuTrigger>
            <DropdownMenuContent
                className="max-h-96 min-w-56"
                side={isMobile ? 'bottom' : 'right'}
                align="start"
                sideOffset={4}
            >
                <DropdownMenuGroup>
                    <DropdownMenuLabel>{t.app.studying}</DropdownMenuLabel>
                    {languages.map((language) => (
                        <DropdownMenuItem
                            key={language.code}
                            onClick={() =>
                                router.put('/study-language', { language: language.code }, { preserveScroll: true })
                            }
                        >
                            <span className="w-6 text-xs text-muted-foreground uppercase">{language.code}</span>
                            {languageName(language.code, language.name)}
                            {language.code === current?.code && <CheckIcon className="ml-auto" />}
                        </DropdownMenuItem>
                    ))}
                </DropdownMenuGroup>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

function NavUser({ user }: { user: User }) {
    const { t } = useI18n();
    const { isMobile } = useSidebar();

    return (
        <SidebarMenu>
            <SidebarMenuItem>
                <DropdownMenu>
                    <DropdownMenuTrigger
                        render={<SidebarMenuButton size="lg" className="data-popup-open:bg-sidebar-accent" />}
                    >
                        <FaceAvatar name={user.name} size={32} />
                        <div className="grid flex-1 text-left text-sm leading-tight">
                            <span className="truncate font-medium">{user.name}</span>
                            <span className="truncate text-xs text-muted-foreground">{user.email}</span>
                        </div>
                        <ChevronsUpDownIcon className="ml-auto size-4" />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent
                        className="min-w-56"
                        side={isMobile ? 'bottom' : 'right'}
                        align="end"
                        sideOffset={4}
                    >
                        <DropdownMenuGroup>
                            <DropdownMenuLabel className="flex items-center gap-2.5">
                                <FaceAvatar name={user.name} size={32} />
                                <span className="grid min-w-0 gap-0.5">
                                    <span className="truncate text-sm font-medium text-foreground">{user.name}</span>
                                    <span className="truncate text-xs font-normal">{user.email}</span>
                                </span>
                            </DropdownMenuLabel>
                        </DropdownMenuGroup>
                        <DropdownMenuSeparator />
                        <div className="flex items-center justify-between gap-2 py-1 ps-1.5 pe-0.5">
                            <span className="text-sm">{t.userMenu.theme}</span>
                            <ThemeSwitcher />
                        </div>
                        <DropdownMenuGroup>
                            <LanguageSubmenu />
                        </DropdownMenuGroup>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem className="cursor-pointer" onClick={() => router.post('/logout')}>
                            <LogOutIcon />
                            {t.userMenu.signOut}
                        </DropdownMenuItem>
                    </DropdownMenuContent>
                </DropdownMenu>
            </SidebarMenuItem>
        </SidebarMenu>
    );
}
