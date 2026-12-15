import {
    ArrowLeft01Icon,
    ArrowRight01Icon,
    Menu01Icon,
    PencilEdit02Icon,
    TextAlignLeftIcon,
} from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { Link } from '@inertiajs/react';
import type { MDXComponents } from 'mdx/types';
import { Suspense, use, useCallback, useEffect, useState, type ComponentType } from 'react';

import { mdxComponents, OriginContext } from '@/components/docs/mdx-components';
import { PageActions } from '@/components/docs/page-actions';
import { SearchDialog, SearchTrigger, useSearchHotkey } from '@/components/docs/search-dialog';
import { DocsSidebar } from '@/components/docs/sidebar';
import { useDocsStrings } from '@/components/docs/strings';
import { DocsToc, TocList, useActiveHeading } from '@/components/docs/toc';
import type { DocsLink, DocsNode, DocsPage, DocsSite } from '@/components/docs/types';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Sheet, SheetContent, SheetTitle } from '@/components/ui/sheet';
import { Skeleton } from '@/components/ui/skeleton';
import MarketingLayout from '@/layouts/marketing-layout';
import { useI18n } from '@/lib/i18n';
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

function MobileBar({ page, docs, onSearch }: { page: DocsPage; docs: DocsSite; onSearch: () => void }) {
    const s = useDocsStrings();
    const [menu, setMenu] = useState(false);
    const [toc, setToc] = useState(false);
    const headings = page.toc ?? [];
    const active = useActiveHeading(headings);

    return (
        <div className="sticky top-14 z-30 flex h-11 items-center gap-1 border-b border-foreground/[0.06] bg-background/85 px-3 backdrop-blur-lg lg:hidden">
            <button
                type="button"
                onClick={() => setMenu(true)}
                className="flex items-center gap-1.5 rounded-lg px-2 py-1.5 text-sm hover:bg-muted"
            >
                <HugeiconsIcon icon={Menu01Icon} className="size-4" />
                {s.menu}
            </button>
            <Sheet open={menu} onOpenChange={setMenu}>
                <SheetContent side="left" className="w-80 gap-0 overflow-y-auto p-4">
                    <SheetTitle className="mb-4 text-base">{docs.title}</SheetTitle>
                    <DocsSidebar tree={docs.tree} current={page.url} onNavigate={() => setMenu(false)} />
                </SheetContent>
            </Sheet>
            {headings.length > 0 && (
                <Popover open={toc} onOpenChange={setToc}>
                    <PopoverTrigger className="flex min-w-0 items-center gap-1.5 rounded-lg px-2 py-1.5 text-sm text-muted-foreground hover:bg-muted xl:hidden">
                        <HugeiconsIcon icon={TextAlignLeftIcon} className="size-4 shrink-0" />
                        <span className="truncate">
                            {headings.find((heading) => heading.id === active)?.text ?? s.onThisPage}
                        </span>
                    </PopoverTrigger>
                    <PopoverContent align="start" className="max-h-[60vh] w-72 overflow-y-auto">
                        <TocList toc={headings} active={active} onNavigate={() => setToc(false)} />
                    </PopoverContent>
                </Popover>
            )}
            <SearchTrigger onClick={onSearch} className="ms-auto w-auto border-0 bg-transparent" />
        </div>
    );
}

export default function DocsShow({ page, docs, neighbours }: DocsShowProps) {
    const s = useDocsStrings();
    const { locale } = useI18n();
    const [searching, setSearching] = useState(false);
    const openSearch = useCallback(() => setSearching(true), []);
    useSearchHotkey(openSearch);

    const crumb = section(docs.tree, page.url);
    const title = page.url === '/docs' ? docs.title : `${page.title} · ${docs.title}`;

    return (
        <MarketingLayout title={title} description={page.description}>
            <OriginContext value={docs.origin}>
                <MobileBar page={page} docs={docs} onSearch={openSearch} />
                <SearchDialog open={searching} onOpenChange={setSearching} />

                <div className="mx-auto flex w-full max-w-[88rem]">
                    <aside className="sticky top-14 hidden h-[calc(100svh-3.5rem)] w-64 shrink-0 flex-col gap-5 overflow-y-auto border-e border-foreground/[0.06] px-4 py-6 lg:flex">
                        <SearchTrigger onClick={openSearch} />
                        <DocsSidebar tree={docs.tree} current={page.url} />
                    </aside>

                    <div className="flex min-w-0 flex-1 justify-center">
                        <article className="w-full max-w-3xl min-w-0 px-6 pt-8 pb-16 sm:px-10 lg:pt-12">
                            {crumb && (
                                <p className="mb-3 text-sm font-medium text-yellow-700 dark:text-yellow-400">{crumb}</p>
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
                    </div>

                    <aside className="sticky top-14 hidden h-[calc(100svh-3.5rem)] w-60 shrink-0 overflow-y-auto py-12 pe-6 xl:block">
                        <DocsToc toc={page.toc ?? []} />
                    </aside>
                </div>
            </OriginContext>
        </MarketingLayout>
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
