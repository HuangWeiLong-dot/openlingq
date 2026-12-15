import {
    Alert02Icon,
    ArrowRight01Icon,
    BookOpen01Icon,
    BulbIcon,
    InformationCircleIcon,
} from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { Link } from '@inertiajs/react';
import type { MDXComponents } from 'mdx/types';
import {
    Children,
    createContext,
    isValidElement,
    useContext,
    useState,
    type ComponentProps,
    type ReactElement,
    type ReactNode,
} from 'react';

import { DocsCodeBlock } from '@/components/docs/code-block';
import { ORIGIN_PLACEHOLDER } from '@/components/docs/mdx-plugins';
import { DocsIcon } from '@/components/docs/icons';
import { useDocsStrings } from '@/components/docs/strings';
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '@/components/ui/accordion';
import { Kbd as UiKbd } from '@/components/ui/kbd';
import { Tabs as UiTabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useLocalePath } from '@/lib/seo';
import { cn } from '@/lib/utils';

/** Pages write this address (docs/markdown.go); readers see their server's. */
const ORIGIN_TOKEN = 'https://openlingq.example.com';
export const OriginContext = createContext(ORIGIN_TOKEN);

function useOrigin(text: string) {
    return text.replaceAll(ORIGIN_TOKEN, useContext(OriginContext));
}

function textOf(node: ReactNode): string {
    if (typeof node === 'string' || typeof node === 'number') return String(node);
    if (Array.isArray(node)) return node.map(textOf).join('');
    if (isValidElement<{ children?: ReactNode }>(node)) return textOf(node.props.children);

    return '';
}

function Heading({ as: Tag, className, children, id, ...props }: ComponentProps<'h2'> & { as: 'h2' | 'h3' | 'h4' }) {
    return (
        <Tag id={id} className={cn('group/heading scroll-mt-28 font-semibold tracking-tight', className)} {...props}>
            {children}
            {id && (
                <a
                    href={`#${id}`}
                    aria-hidden
                    tabIndex={-1}
                    className="ms-2 text-muted-foreground/60 opacity-0 transition-opacity group-hover/heading:opacity-100"
                >
                    #
                </a>
            )}
        </Tag>
    );
}

function Anchor({ href = '', children, ...props }: ComponentProps<'a'>) {
    const lp = useLocalePath();
    const className = 'font-medium text-link';
    if (href.startsWith('/') && !href.startsWith('//')) {
        return (
            <Link href={lp(href)} className={className}>
                {children}
            </Link>
        );
    }
    if (href.startsWith('#')) {
        return (
            <a href={href} className={className} {...props}>
                {children}
            </a>
        );
    }

    return (
        <a href={href} className={className} target="_blank" rel="noreferrer" {...props}>
            {children}
        </a>
    );
}

function InlineCode({ children }: { children?: ReactNode }) {
    const text = useOrigin(textOf(children));

    return (
        <code className="rounded-md border border-foreground/[0.06] bg-muted/70 px-1.5 py-0.5 font-mono text-[0.85em] break-words">
            {text}
        </code>
    );
}

function Pre({ children, ...props }: ComponentProps<'pre'> & { 'data-title'?: string; 'data-html'?: string }) {
    const code = Children.only(children) as ReactElement<{ className?: string; children?: ReactNode }>;
    const language = /language-(\S+)/.exec(code.props.className ?? '')?.[1];
    const origin = useContext(OriginContext);
    const text = textOf(code.props.children).replaceAll(ORIGIN_TOKEN, origin);
    // Highlighted while building (mdx-plugins.ts); the address is the only part left to fill in.
    const html = props['data-html']?.replaceAll(ORIGIN_PLACEHOLDER, escapeHtml(origin));

    return <DocsCodeBlock code={text} language={language} title={props['data-title']} html={html} />;
}

function escapeHtml(text: string) {
    return text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;');
}

const CALLOUTS = {
    info: {
        icon: InformationCircleIcon,
        tone: 'text-sky-600 dark:text-sky-400',
        ring: 'border-sky-500/25 bg-sky-500/[0.04]',
    },
    tip: {
        icon: BulbIcon,
        tone: 'text-emerald-600 dark:text-emerald-400',
        ring: 'border-emerald-500/25 bg-emerald-500/[0.04]',
    },
    warn: {
        icon: Alert02Icon,
        tone: 'text-amber-600 dark:text-amber-400',
        ring: 'border-amber-500/30 bg-amber-500/[0.05]',
    },
    error: {
        icon: Alert02Icon,
        tone: 'text-rose-600 dark:text-rose-400',
        ring: 'border-rose-500/30 bg-rose-500/[0.05]',
    },
};

export function Callout({ type = 'info', title, children }: { type?: string; title?: string; children?: ReactNode }) {
    const style = CALLOUTS[type as keyof typeof CALLOUTS] ?? CALLOUTS.info;

    return (
        <div className={cn('my-6 flex gap-3 rounded-xl border px-4 py-3.5 text-[15px]', style.ring)}>
            <HugeiconsIcon icon={style.icon} className={cn('mt-0.5 size-[18px] shrink-0', style.tone)} />
            <div className="min-w-0 flex-1 [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 [&_p]:my-2">
                {title && <p className="!mt-0 font-semibold text-foreground">{title}</p>}
                {children}
            </div>
        </div>
    );
}

export function Steps({ children }: { children?: ReactNode }) {
    return (
        <div className="docs-steps my-8 ms-3.5 border-s border-foreground/10 ps-7 [counter-reset:step]">{children}</div>
    );
}

export function Step({ children }: { children?: ReactNode }) {
    return (
        <div className="relative pb-6 [counter-increment:step] last:pb-0 before:absolute before:-start-[calc(1.75rem+0.875rem+0.5px)] before:top-0 before:grid before:size-7 before:place-items-center before:rounded-full before:border before:border-foreground/10 before:bg-background before:font-mono before:text-xs before:font-semibold before:content-[counter(step)] [&>*:first-child]:mt-0 [&>h3]:mt-0 [&>h3]:pt-0.5">
            {children}
        </div>
    );
}

export function Tabs({ children }: { children?: ReactNode }) {
    const tabs = Children.toArray(children).filter(isValidElement<{ value: string; children?: ReactNode }>);
    const [value, setValue] = useState(tabs[0]?.props.value);

    return (
        <UiTabs value={value} onValueChange={(next) => setValue(next as string)} className="my-6 gap-0">
            <TabsList
                variant="line"
                className="w-full justify-start overflow-x-auto overflow-y-hidden border-b [scrollbar-width:none]"
            >
                {tabs.map((tab) => (
                    <TabsTrigger key={tab.props.value} value={tab.props.value} className="flex-none">
                        {tab.props.value}
                    </TabsTrigger>
                ))}
            </TabsList>
            {tabs.map((tab) => (
                <TabsContent key={tab.props.value} value={tab.props.value} className="pt-2 [&>*:first-child]:mt-3">
                    {tab.props.children}
                </TabsContent>
            ))}
        </UiTabs>
    );
}

/** Its content is laid out by Tabs. */
export function Tab({ children }: { value: string; children?: ReactNode }) {
    return <>{children}</>;
}

export function Cards({ children }: { children?: ReactNode }) {
    return <div className="my-6 grid gap-3 sm:grid-cols-2">{children}</div>;
}

export function Card({
    title,
    href,
    icon,
    children,
}: {
    title: string;
    href: string;
    icon?: string;
    children?: ReactNode;
}) {
    const content = (
        <>
            <span className="flex items-center gap-2.5 font-medium text-foreground">
                <span className="grid size-7 place-items-center rounded-lg bg-muted text-foreground/80 ring-1 ring-foreground/[0.06]">
                    {icon ? (
                        <DocsIcon name={icon} className="size-4" />
                    ) : (
                        <HugeiconsIcon icon={BookOpen01Icon} className="size-4" />
                    )}
                </span>
                {title}
                <HugeiconsIcon
                    icon={ArrowRight01Icon}
                    className="ms-auto size-4 text-muted-foreground transition-transform group-hover/card:translate-x-0.5"
                />
            </span>
            <span className="text-sm text-muted-foreground [&_p]:m-0">{children}</span>
        </>
    );
    const lp = useLocalePath();
    const className =
        'group/card flex flex-col gap-2 rounded-xl border bg-card p-4 no-underline transition-colors hover:border-foreground/20 hover:bg-muted/40';

    return href.startsWith('/') ? (
        <Link href={lp(href)} className={className}>
            {content}
        </Link>
    ) : (
        <a href={href} className={className} target="_blank" rel="noreferrer">
            {content}
        </a>
    );
}

export function Accordions({ children }: { children?: ReactNode }) {
    return (
        <Accordion multiple className="my-6 rounded-xl border px-4">
            {children}
        </Accordion>
    );
}

export function DocsAccordion({ title, children }: { title: string; children?: ReactNode }) {
    return (
        <AccordionItem value={title}>
            <AccordionTrigger className="text-[15px] font-medium hover:no-underline">{title}</AccordionTrigger>
            <AccordionContent className="text-[15px] text-foreground/80 [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 [&_p]:my-2">
                {children}
            </AccordionContent>
        </AccordionItem>
    );
}

export function TypeTable({ children }: { children?: ReactNode }) {
    return <div className="my-6 divide-y overflow-hidden rounded-xl border">{children}</div>;
}

export function Field({
    name,
    type,
    default: defaultValue,
    required,
    children,
}: {
    name: string;
    type?: string;
    default?: string;
    required?: boolean;
    children?: ReactNode;
}) {
    const s = useDocsStrings();

    return (
        <div className="flex flex-col gap-1.5 px-4 py-3 text-sm">
            <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                <code className="font-mono text-[13px] font-semibold text-foreground">{name}</code>
                {type && <code className="font-mono text-xs text-sky-700 dark:text-sky-300">{type}</code>}
                {required && (
                    <span className="rounded-md bg-rose-500/10 px-1.5 py-px text-[11px] font-medium text-rose-700 dark:text-rose-300">
                        {s.required}
                    </span>
                )}
                {defaultValue !== undefined && defaultValue !== '' && (
                    <span className="ms-auto text-xs text-muted-foreground">
                        {s.defaultValue}{' '}
                        <code className="rounded bg-muted px-1 py-px font-mono text-foreground/80">{defaultValue}</code>
                    </span>
                )}
            </div>
            <div className="text-muted-foreground [&_p]:m-0">{children}</div>
        </div>
    );
}

export function Kbd({ children }: { children?: ReactNode }) {
    return <UiKbd className="align-[0.1em]">{children}</UiKbd>;
}

/** How every element and component of an MDX page renders. */
export const mdxComponents: MDXComponents = {
    h2: (props) => (
        <Heading
            as="h2"
            className="mt-12 mb-4 border-t pt-8 text-2xl first:mt-0 first:border-0 first:pt-0"
            {...props}
        />
    ),
    h3: (props) => <Heading as="h3" className="mt-8 mb-3 text-lg" {...props} />,
    h4: (props) => <Heading as="h4" className="mt-6 mb-2 text-base" {...props} />,
    p: (props) => <p className="my-4 leading-7 text-foreground/85" {...props} />,
    a: Anchor,
    strong: (props) => <strong className="font-semibold text-foreground" {...props} />,
    ul: (props) => <ul className="my-4 list-disc ps-6 marker:text-foreground/30 [&_ul]:my-1.5" {...props} />,
    ol: (props) => <ol className="my-4 list-decimal ps-6 marker:text-muted-foreground [&_ol]:my-1.5" {...props} />,
    li: (props) => <li className="my-1.5 ps-1 leading-7 text-foreground/85 [&>p]:my-1" {...props} />,
    blockquote: (props) => <blockquote className="my-5 border-s-2 ps-4 text-muted-foreground italic" {...props} />,
    hr: () => <hr className="my-10 border-foreground/10" />,
    table: (props) => (
        <div className="my-6 overflow-x-auto rounded-xl border">
            <table className="w-full border-collapse text-left text-sm" {...props} />
        </div>
    ),
    thead: (props) => <thead className="bg-muted/50" {...props} />,
    th: (props) => <th className="border-b px-3.5 py-2.5 font-medium whitespace-nowrap text-foreground" {...props} />,
    td: (props) => (
        <td className="border-b px-3.5 py-2.5 align-top text-foreground/80 [tr:last-child>&]:border-0" {...props} />
    ),
    img: (props) => <img className="my-6 rounded-xl border" loading="lazy" alt="" {...props} />,
    code: InlineCode,
    pre: Pre,
    Callout,
    Steps,
    Step,
    Tabs,
    Tab,
    Cards,
    Card,
    Accordions,
    Accordion: DocsAccordion,
    TypeTable,
    Field,
    Kbd,
};
