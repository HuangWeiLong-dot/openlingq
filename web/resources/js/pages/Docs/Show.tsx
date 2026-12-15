import { ArrowLeft01Icon, ArrowRight01Icon, PencilEdit02Icon, TextAlignLeftIcon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { Link, usePage } from '@inertiajs/react';
import type { MDXComponents } from 'mdx/types';
import { Suspense, use, useCallback, useEffect, useState, type ComponentType } from 'react';

import { AppLogo } from '@/components/app-logo';
import { mdxComponents, OriginContext } from '@/components/docs/mdx-components';
import { PageActions } from '@/components/docs/page-actions';
import { SearchDialog, SearchTrigger, useSearchHotkey } from '@/components/docs/search-dialog';
import { DocsSidebar } from '@/components/docs/sidebar';
import { useDocsStrings } from '@/components/docs/strings';
import { DocsToc, TocList, useActiveHeading } from '@/components/docs/toc';
import type { DocsLink, DocsNode, DocsPage, DocsSite } from '@/components/docs/types';
import { GithubLogo } from '@/components/github-logo';
import { LanguageSwitcher } from '@/components/language-switcher';
import { ThemeSwitcher } from '@/components/theme-switcher';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Separator } from '@/components/ui/separator';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarHeader,
    SidebarInset,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarProvider,
    SidebarTrigger,
} from '@/components/ui/sidebar';
import { Skeleton } from '@/components/ui/skeleton';
import { useI18n } from '@/lib/i18n';
import { GITHUB_URL } from '@/lib/links';
import { useLocalePath } from '@/lib/seo';
import { cn } from '@/lib/utils';

interface DocsShowProps {
    slug: string;
    page: DocsPage;
    docs: DocsSite;
    neighbours: { prev: DocsLink | null; next: DocsLink | null };
}

type MdxModule = { default: ComponentType<{ components?: MDXComponents }> };

// Each page is its own chunk, loaded when it's shown, so the documentation
// adds nothing to the app's bundle. The SSR server loads them all up front,
// so it renders every page in full.
const pages = import.meta.glob<MdxModule>('/resources/docs/**/*.mdx');
const loading = new Map<string, Promise<MdxModule>>();

/** A page's module, as a promise that use() reads at once after it settles. */
function loadPage(key: string) {
    let page = loading.get(key);
    if (!page) {
        const promise = pages[key]() as Promise<MdxModule> & { status?: string; value?: MdxModule };
        void promise.then((module) => {
            promise.status = 'fulfilled';
            promise.value = module;
        });
        page = promise;
        loading.set(key, page);
    }

    return page;
}

if (import.meta.env.SSR) {
    await Promise.all(Object.keys(pages).map(loadPage));
}

function PageBody({ file }: { file: string }) {
    const { default: Content } = use(loadPage(`/resources/docs/${file}`));

    // The headings exist only once the page has loaded, after Inertia has
    // tried to scroll to the link's #heading.
    useEffect(() => {
        const id = decodeURIComponent(window.location.hash.slice(1));
        if (id) document.getElementById(id)?.scrollIntoView();
    }, [file]);

    return <Content components={mdxComponents} />;
}

function BodySkeleton() {
    return (
        <div className="flex flex-col gap-3 py-2" aria-hidden>
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-11/12" />
            <Skeleton className="h-4 w-4/5" />
            <Skeleton className="mt-6 h-6 w-1/3" />
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-3/4" />
        </div>
    );
}

/** The folder holding the page, for the breadcrumb above its title. */
function section(tree: DocsNode[], url: string) {
    let group: string | undefined;
    for (const node of tree) {
        if (node.type === 'separator') group = node.title;
        if (node.type === 'folder' && node.children?.some((child) => child.url === url)) return node.title;
        if (node.type === 'page' && node.url === url) return group;
    }

    return group;
}

/** The page's headings, as a menu in the header when there's no room for the side list. */
function TocMenu({ page }: { page: DocsPage }) {
    const s = useDocsStrings();
    const [open, setOpen] = useState(false);
    const headings = page.toc ?? [];
    const active = useActiveHeading(headings);
    if (headings.length === 0) return null;

    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger className="flex max-w-56 min-w-0 items-center gap-1.5 rounded-lg px-2 py-1.5 text-sm text-muted-foreground hover:bg-muted xl:hidden">
                <HugeiconsIcon icon={TextAlignLeftIcon} className="size-4 shrink-0" />
                <span className="truncate">
                    {headings.find((heading) => heading.id === active)?.text ?? s.onThisPage}
                </span>
            </PopoverTrigger>
            <PopoverContent align="end" className="max-h-[60vh] w-72 overflow-y-auto">
                <TocList toc={headings} active={active} onNavigate={() => setOpen(false)} />
            </PopoverContent>
        </Popover>
    );
}

function DocsNav({ docs, page, onSearch }: { docs: DocsSite; page: DocsPage; onSearch: () => void }) {
    const s = useDocsStrings();
    const { t } = useI18n();
    const { auth } = usePage().props;
    const lp = useLocalePath();

    return (
        <Sidebar variant="inset">
            <SidebarHeader>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton size="lg" render={<Link href={lp('/')} />}>
                            <div className="flex flex-col gap-0.5 px-1 leading-none">
                                <AppLogo className="text-base" />
                                <span className="text-xs text-muted-foreground">{s.docs}</span>
                            </div>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
                <SearchTrigger onClick={onSearch} className="bg-background" />
            </SidebarHeader>
            <SidebarContent>
                <DocsSidebar tree={docs.tree} current={page.url} />
            </SidebarContent>
            <SidebarFooter>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton render={<Link href={auth.user ? '/dashboard' : '/login'} />}>
                            <HugeiconsIcon icon={ArrowRight01Icon} />
                            <span>{auth.user ? t.nav.goToDashboard : t.nav.signIn}</span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                    <SidebarMenuItem>
                        <SidebarMenuButton render={<a href={GITHUB_URL} target="_blank" rel="noreferrer" />}>
                            <GithubLogo viewBox="-10 -10 118 116" />
                            <span>{t.nav.github}</span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
                <div className="flex items-center justify-between px-2 pt-1">
                    <LanguageSwitcher />
                    <ThemeSwitcher />
                </div>
            </SidebarFooter>
        </Sidebar>
    );
}

export default function DocsShow({ page, docs, neighbours }: DocsShowProps) {
    const s = useDocsStrings();
    const { locale } = useI18n();
    const [searching, setSearching] = useState(false);
    const openSearch = useCallback(() => setSearching(true), []);
    useSearchHotkey(openSearch);

    const crumb = section(docs.tree, page.url);

    return (
        <OriginContext value={docs.origin}>
            <SidebarProvider className="selection:bg-sky-300/50 dark:selection:bg-sky-400/30">
                <DocsNav docs={docs} page={page} onSearch={openSearch} />
                <SearchDialog open={searching} onOpenChange={setSearching} />
                <SidebarInset>
                    <header className="sticky top-0 z-10 flex h-14 shrink-0 items-center gap-2 rounded-t-xl border-b bg-background/90 px-4 backdrop-blur">
                        <SidebarTrigger className="-ml-1 max-md:size-9" />
                        <Separator orientation="vertical" className="mr-1 data-vertical:h-4 data-vertical:self-auto" />
                        <div className="flex min-w-0 flex-1 items-center gap-1.5 text-sm">
                            {crumb && (
                                <>
                                    <span className="hidden truncate text-muted-foreground md:inline">{crumb}</span>
                                    <span className="hidden text-muted-foreground md:inline">/</span>
                                </>
                            )}
                            <span className="truncate font-medium">{page.title}</span>
                        </div>
                        <TocMenu page={page} />
                    </header>

                    <div className="flex flex-1 justify-center gap-10 px-6 sm:px-10">
                        <article className="w-full max-w-3xl min-w-0 pt-8 pb-16 lg:pt-12">
                            {crumb && (
                                <p className="mb-3 text-sm font-medium text-sky-700 dark:text-sky-400">{crumb}</p>
                            )}
                            <h1 className="text-3xl font-semibold tracking-tight text-balance sm:text-4xl">
                                {page.title}
                            </h1>
                            {page.description && (
                                <p className="mt-3 text-lg text-pretty text-muted-foreground">{page.description}</p>
                            )}
                            <div className="mt-6 border-b border-foreground/[0.06] pb-6">
                                <PageActions page={page} origin={docs.origin} />
                            </div>

                            {page.locale !== locale && (
                                <p className="mt-6 rounded-lg border border-dashed px-3.5 py-2.5 text-sm text-muted-foreground">
                                    {s.notTranslated}
                                </p>
                            )}

                            <div className="mt-8" lang={page.locale}>
                                <Suspense fallback={<BodySkeleton />}>
                                    <PageBody key={page.file} file={page.file} />
                                </Suspense>
                            </div>

                            <footer className="mt-16 flex flex-col gap-6">
                                <a
                                    href={page.editUrl}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="flex w-fit items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
                                >
                                    <HugeiconsIcon icon={PencilEdit02Icon} className="size-4" />
                                    {s.editOnGitHub}
                                </a>
                                <nav className="grid gap-3 sm:grid-cols-2">
                                    {neighbours.prev && (
                                        <Neighbour link={neighbours.prev} label={s.previous} direction="prev" />
                                    )}
                                    {neighbours.next && (
                                        <Neighbour link={neighbours.next} label={s.next} direction="next" />
                                    )}
                                </nav>
                            </footer>
                        </article>

                        <aside className="sticky top-14 hidden h-[calc(100svh-4.5rem)] w-56 shrink-0 overflow-y-auto pt-12 xl:block">
                            <DocsToc toc={page.toc ?? []} />
                        </aside>
                    </div>
                </SidebarInset>
            </SidebarProvider>
        </OriginContext>
    );
}

function Neighbour({ link, label, direction }: { link: DocsLink; label: string; direction: 'prev' | 'next' }) {
    return (
        <Link
            href={link.url}
            className={cn(
                'group flex flex-col gap-1 rounded-xl border p-4 transition-colors hover:border-foreground/20 hover:bg-muted/40',
                direction === 'next' && 'items-end text-end sm:col-start-2',
            )}
        >
            <span className="flex items-center gap-1 text-xs text-muted-foreground">
                {direction === 'prev' && <HugeiconsIcon icon={ArrowLeft01Icon} className="size-3.5" />}
                {label}
                {direction === 'next' && <HugeiconsIcon icon={ArrowRight01Icon} className="size-3.5" />}
            </span>
            <span className="font-medium">{link.title}</span>
        </Link>
    );
}
