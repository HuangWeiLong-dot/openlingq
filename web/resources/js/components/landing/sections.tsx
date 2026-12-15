import {
    AiChat02Icon,
    ArrowRight01Icon,
    Book02Icon,
    Cursor01Icon,
    CheckmarkCircle02Icon,
    DashedLineCircleIcon,
    Database01Icon,
    Download04Icon,
    Globe02Icon,
    HeadphonesIcon,
    RepeatIcon,
    ServerStack01Icon,
    TextFontIcon,
    Tick02Icon,
    Upload04Icon,
} from '@hugeicons/core-free-icons';
import { HugeiconsIcon, type IconSvgElement } from '@hugeicons/react';
import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { DiscordLogo } from '@/components/discord-logo';
import { GithubLogo } from '@/components/github-logo';
import { Illustration, type IllustrationName } from '@/components/illustration';
import { useI18n } from '@/lib/i18n';
import { DISCORD_URL, GITHUB_URL } from '@/lib/links';
import { useCloudPrices } from '@/lib/pricing';
import { LANDING_LANGUAGES, SAMPLE_SENTENCES } from '@/lib/sample-sentences';
import { useLocalePath } from '@/lib/seo';
import { cn } from '@/lib/utils';

import { DitherGradient } from './dither-gradient';
import styles from './landing.module.css';
import { useCodeTokens } from '@/components/code-block';

import { CountUp, GlowCard, Reveal, ScrollTilt } from './motion';
import { ReaderWindow } from './reader-window';
import { Heading, Section, primaryCta, secondaryCta } from './section';

/* ------------------------------------------------------------------ */
/* Hero                                                                */
/* ------------------------------------------------------------------ */

export function Hero() {
    const { name, auth } = usePage().props;
    const { t, format } = useI18n();
    const hero = t.home.hero;

    return (
        <section className="relative isolate overflow-hidden">
            <div aria-hidden="true" className="pointer-events-none absolute inset-0 -z-10">
                <div className={cn('absolute inset-0', styles.grid)} />
                <div className={cn(styles.spotlight, styles.spotlightLeft)} />
                <div className={cn(styles.spotlight, styles.spotlightRight)} />
                <DitherGradient
                    opacity={0.2}
                    className="bottom-1/2 [mask-image:radial-gradient(ellipse_50%_80%_at_top,black,transparent)]"
                />
            </div>

            <HeroCharms />

            <div className="mx-auto flex max-w-6xl flex-col items-center px-6 pt-16 text-center sm:px-10 sm:pt-24">
                <Reveal className="xl:hidden">
                    <Illustration name="book" className="mb-6 w-24 -rotate-3" />
                </Reveal>
                <Reveal>
                    <a
                        href={DISCORD_URL}
                        className={cn(
                            'inline-flex items-center gap-2 rounded-full bg-background/80 py-1 pr-3 pl-1 text-[13px] font-medium shadow-sm ring-1 ring-foreground/[0.08] backdrop-blur',
                            styles.beamBorder,
                        )}
                    >
                        <span className="shrink-0 rounded-full bg-yellow-400/25 px-2 py-0.5 whitespace-nowrap text-[11.5px] font-semibold text-yellow-800 dark:text-yellow-300">
                            {hero.badge}
                        </span>
                        {hero.news}
                        <HugeiconsIcon icon={ArrowRight01Icon} className="size-3.5 text-muted-foreground" />
                    </a>
                </Reveal>

                <Reveal delay={80}>
                    <h1 className="mt-7 max-w-4xl text-[2.75rem] leading-[0.98] font-semibold tracking-[-0.055em] text-balance sm:text-7xl lg:text-[5.25rem]">
                        {hero.title}{' '}
                        <span className={cn('inline-block pb-1', styles.gradientText)}>{hero.titleAccent}</span>
                    </h1>
                </Reveal>

                <Reveal delay={160}>
                    <p className="mt-6 max-w-2xl text-[17px] leading-relaxed text-pretty text-muted-foreground sm:text-lg">
                        {format(hero.description, { name })}
                    </p>
                </Reveal>

                <Reveal delay={240} className="mt-9 flex flex-col items-center gap-4">
                    <div className="flex flex-wrap items-center justify-center gap-3">
                        <Link
                            href={auth.user ? '/dashboard' : auth.registration ? '/register' : '/login'}
                            className={primaryCta}
                        >
                            {auth.user ? t.nav.goToDashboard : auth.registration ? hero.primary : t.nav.signIn}
                            <HugeiconsIcon
                                icon={ArrowRight01Icon}
                                className="size-4 transition-transform group-hover:translate-x-0.5"
                            />
                        </Link>
                        <a href={GITHUB_URL} className={secondaryCta}>
                            <GithubLogo className="size-4" />
                            {hero.secondary}
                        </a>
                    </div>
                    <p className="flex flex-wrap items-center justify-center gap-x-4 gap-y-1 text-[13px] text-muted-foreground">
                        {[hero.free, hero.export].map((item) => (
                            <span key={item} className="inline-flex items-center gap-1.5">
                                <HugeiconsIcon icon={Tick02Icon} className="size-3.5 text-emerald-500" />
                                {item}
                            </span>
                        ))}
                    </p>
                </Reveal>

                <div className="relative mt-16 w-full max-w-5xl sm:mt-20">
                    <ScrollTilt>
                        <ReaderWindow />
                    </ScrollTilt>
                </div>
            </div>
            <div className="h-20 sm:h-28" />
        </section>
    );
}

/* ------------------------------------------------------------------ */
/* The same sentence in many languages                                  */
/* ------------------------------------------------------------------ */

/** "I read a little every day, and every day I understand a little more." */
const SENTENCES = LANDING_LANGUAGES.map((code) => [code, SAMPLE_SENTENCES[code]] as const);

/** Watercolor charms pinned in the margins beside the headline, where there is room for them. */
function HeroCharms() {
    const charms: { name: IllustrationName; className: string; delay: number }[] = [
        { name: 'speech', className: 'top-28 left-[max(1.5rem,calc(50%-37rem))] w-36 -rotate-6', delay: 300 },
        { name: 'pear', className: 'top-[25rem] left-[max(3rem,calc(50%-34rem))] w-24 rotate-6', delay: 420 },
        { name: 'balloon-ride', className: 'top-20 right-[max(2rem,calc(50%-36rem))] w-28 rotate-3', delay: 360 },
        { name: 'teacup', className: 'top-[24rem] right-[max(1.5rem,calc(50%-37rem))] w-32 -rotate-3', delay: 480 },
    ];

    return (
        <div aria-hidden="true" className="pointer-events-none absolute inset-x-0 top-0 hidden h-[36rem] xl:block">
            {charms.map((charm, index) => (
                <Reveal key={charm.name} delay={charm.delay} className={cn('absolute', charm.className)}>
                    <Illustration
                        name={charm.name}
                        className={cn('w-full', index % 2 ? styles.floatSlow : styles.float)}
                    />
                </Reveal>
            ))}
        </div>
    );
}

function nativeName(code: string) {
    const name = new Intl.DisplayNames([code], { type: 'language' }).of(code) ?? code;
    return name.charAt(0).toLocaleUpperCase(code) + name.slice(1);
}

export function Sentences() {
    const { name } = usePage().props;
    const { t, format, tag } = useI18n();
    const lp = useLocalePath();
    const rows = [SENTENCES.slice(0, 7), SENTENCES.slice(7)];
    const local = new Intl.DisplayNames([tag], { type: 'language' });

    return (
        <section className="relative overflow-hidden border-t border-foreground/[0.06] py-14">
            <p className="mx-auto mb-8 max-w-xl px-6 text-center text-sm text-pretty text-muted-foreground">
                {format(t.home.sentences, { name })}
            </p>
            <div className={cn('flex flex-col gap-4', styles.fadeEdges)}>
                {rows.map((row, index) => (
                    <div key={index} className={cn('overflow-hidden', styles.marqueeHost)}>
                        <div
                            className={cn(styles.marquee, index % 2 === 1 && styles.marqueeReverse)}
                            style={{ ['--duration' as string]: `${row.length * 9}s` }}
                        >
                            {[...row, ...row].map(([code, sentence], position) => (
                                <figure
                                    key={`${code}-${position}`}
                                    className="mx-2 flex w-[320px] shrink-0 flex-col justify-between gap-4 rounded-2xl border border-foreground/[0.08] bg-card p-5 shadow-[0_1px_2px_rgb(0_0_0/0.04)]"
                                >
                                    <blockquote
                                        lang={code}
                                        className="text-[14.5px] leading-relaxed text-foreground/85"
                                    >
                                        {sentence}
                                    </blockquote>
                                    <figcaption className="flex items-center justify-between gap-3 text-[12px]">
                                        <span lang={code} className="font-semibold">
                                            {nativeName(code)}
                                        </span>
                                        <span className="text-muted-foreground">{local.of(code)}</span>
                                    </figcaption>
                                </figure>
                            ))}
                        </div>
                    </div>
                ))}
            </div>
            <p className="mt-8 text-center text-sm">
                <Link href={lp('/learn')} className="text-link">
                    {t.footer.allLanguages} →
                </Link>
            </p>
        </section>
    );
}

/* ------------------------------------------------------------------ */
/* Numbers                                                             */
/* ------------------------------------------------------------------ */

export function Stats() {
    const { t, tag } = useI18n();
    const stats: { value: number; label: string; format?: Intl.NumberFormatOptions }[] = [
        {
            value: 0,
            label: t.home.stats.selfHost,
            format: { style: 'currency', currency: 'EUR', maximumFractionDigits: 0 },
        },
        { value: 100, label: t.home.stats.openSource, format: { style: 'unit', unit: 'percent' } },
        { value: 3, label: t.home.stats.interface },
    ];

    return (
        <section className="border-t border-foreground/[0.06]">
            <div className="mx-auto grid max-w-6xl border-x border-foreground/[0.06] sm:grid-cols-3">
                {stats.map((stat, index) => (
                    <div
                        key={stat.label}
                        className={cn(
                            'flex flex-col gap-1 px-6 py-10 sm:px-10',
                            index > 0 && 'border-t border-foreground/[0.06] sm:border-t-0 sm:border-l',
                        )}
                    >
                        <p className="text-4xl font-semibold tracking-[-0.05em] sm:text-5xl">
                            <CountUp value={stat.value} locale={tag} format={stat.format} />
                        </p>
                        <p className="text-[13.5px] text-muted-foreground">{stat.label}</p>
                    </div>
                ))}
            </div>
        </section>
    );
}

/* ------------------------------------------------------------------ */
/* Features bento                                                      */
/* ------------------------------------------------------------------ */

function BentoCard({
    title,
    description,
    icon,
    children,
    className,
}: {
    title: string;
    description: string;
    icon: IconSvgElement;
    children: ReactNode;
    className?: string;
}) {
    return (
        <GlowCard
            className={cn(
                'flex h-full flex-col overflow-hidden rounded-2xl border border-foreground/[0.08] bg-card shadow-[0_1px_2px_rgb(0_0_0/0.04)]',
                className,
            )}
        >
            <div className="relative min-h-[220px] flex-1 overflow-hidden border-b border-foreground/[0.06] bg-muted/20 dark:bg-neutral-900/30">
                {children}
            </div>
            <div className="flex flex-col gap-1.5 p-6">
                <h3 className="flex items-center gap-2 text-[15px] font-semibold tracking-[-0.01em]">
                    <HugeiconsIcon icon={icon} className="size-4 text-yellow-600 dark:text-yellow-400" />
                    {title}
                </h3>
                <p className="text-sm leading-relaxed text-muted-foreground">{description}</p>
            </div>
        </GlowCard>
    );
}

const chip = 'rounded-md bg-background px-1.5 py-0.5 ring-1 ring-foreground/[0.08]';

function ImportSkeleton() {
    const { t } = useI18n();
    const f = t.home.features;

    return (
        <div aria-hidden="true" className="absolute inset-0 flex flex-col gap-3 p-6">
            <div className="flex h-24 flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-foreground/15 bg-background/60 text-[13px] text-muted-foreground">
                <HugeiconsIcon icon={Upload04Icon} className="size-5" />
                <span>
                    {f.importDrop}
                    <span className={styles.caret} />
                </span>
            </div>
            <ul className="flex flex-col gap-2">
                {f.importKinds.map((kind, index) => (
                    <li
                        key={kind}
                        className="flex items-center gap-3 rounded-xl bg-background p-2.5 ring-1 ring-foreground/[0.07]"
                        style={{ opacity: 1 - index * 0.25 }}
                    >
                        <span className="grid size-8 place-items-center rounded-md bg-muted">
                            <HugeiconsIcon
                                icon={[Book02Icon, Globe02Icon, TextFontIcon][index] ?? Book02Icon}
                                className="size-4"
                            />
                        </span>
                        <span className="text-[13px] font-medium">{kind}</span>
                        <span className="ml-auto h-1.5 w-1/3 overflow-hidden rounded-full bg-foreground/[0.07]">
                            <span
                                className="block h-full rounded-full bg-yellow-400"
                                style={{ width: `${80 - index * 30}%` }}
                            />
                        </span>
                    </li>
                ))}
            </ul>
        </div>
    );
}

function LookupSkeleton() {
    const { t } = useI18n();
    const r = t.home.reader;

    return (
        <div aria-hidden="true" className="absolute inset-0 flex flex-col justify-center gap-3 p-6 text-[14px]">
            <p lang="es" className="leading-loose">
                Ahora <span className="rounded-[5px] bg-sky-500/15 px-1 py-0.5 ring-2 ring-yellow-500">reconoce</span>{' '}
                casi todas las palabras.
            </p>
            <div className="rounded-xl bg-background p-3 shadow-sm ring-1 ring-foreground/[0.08]">
                <p lang="es" className="font-semibold">
                    reconoce
                </p>
                <div className="mt-2 grid grid-cols-3 gap-1 text-[11px] font-medium">
                    <span className="rounded-md px-1.5 py-1 text-center ring-1 ring-foreground/10">{r.new}</span>
                    <span className="rounded-md bg-yellow-300/50 px-1.5 py-1 text-center text-yellow-950 ring-1 ring-yellow-500/40 dark:bg-yellow-400/20 dark:text-yellow-100">
                        {r.learning}
                    </span>
                    <span className="rounded-md px-1.5 py-1 text-center ring-1 ring-foreground/10">{r.known}</span>
                </div>
            </div>
        </div>
    );
}

function LemmaSkeleton() {
    const forms = [
        ['went', 'go'],
        ['allait', 'aller'],
        ['fue', 'ir'],
        ['ging', 'gehen'],
    ];

    return (
        <div aria-hidden="true" className="absolute inset-0 flex flex-col justify-center gap-2.5 p-6 text-[13px]">
            {forms.map(([form, lemma]) => (
                <div key={form} className="flex items-center gap-2.5">
                    <span className={cn(chip, 'w-20 text-center')}>{form}</span>
                    <span className="h-px flex-1 border-t border-dashed border-foreground/20" />
                    <span className="w-20 rounded-md bg-yellow-300/40 px-1.5 py-0.5 text-center font-medium dark:bg-yellow-400/20">
                        {lemma}
                    </span>
                </div>
            ))}
        </div>
    );
}

function ListenSkeleton() {
    const bars = Array.from(
        { length: 64 },
        (_, index) => 20 + Math.round(Math.abs(Math.sin(index * 1.7) * 60 + Math.cos(index * 0.6) * 20)),
    );
    const sentences = [
        'Cada mañana, Lucía lee un artículo en el tren.',
        'Al principio entendía muy poco.',
        'Ahora reconoce casi todas las palabras.',
    ];

    return (
        <div aria-hidden="true" className="absolute inset-0 flex flex-col justify-center gap-4 p-6">
            <ol lang="es" className="flex flex-col gap-1.5 text-[13.5px]">
                {sentences.map((sentence, index) => (
                    <li
                        key={sentence}
                        className={cn(
                            'rounded-lg px-2.5 py-1.5',
                            index === 1
                                ? 'bg-yellow-300/40 font-medium dark:bg-yellow-400/15'
                                : 'text-muted-foreground',
                        )}
                    >
                        {sentence}
                    </li>
                ))}
            </ol>
            <div className="relative flex h-12 items-center gap-[3px] overflow-hidden rounded-lg bg-background px-3 ring-1 ring-foreground/[0.07]">
                {bars.map((height, index) => (
                    <span
                        key={index}
                        className="min-w-px flex-1 rounded-full bg-foreground/20"
                        style={{ height: `${height}%` }}
                    />
                ))}
                <span
                    className={cn('absolute inset-y-0 w-px bg-yellow-500 shadow-[0_0_8px_#eab308]', styles.playhead)}
                />
            </div>
        </div>
    );
}

function LanguagesSkeleton() {
    const languages = [
        'English',
        'Español',
        'Français',
        'Deutsch',
        'Português',
        'Italiano',
        '日本語',
        '한국어',
        '中文',
        'ไทย',
        'Nederlands',
        'Svenska',
        'Türkçe',
        'Polski',
        'Русский',
        'Čeština',
        'Ελληνικά',
        'Suomi',
    ];

    return (
        <div aria-hidden="true" className="absolute inset-0 flex flex-col justify-center gap-2.5 overflow-hidden py-6">
            {[0, 1, 2].map((row) => (
                <div key={row} className={cn('overflow-hidden', styles.fadeEdges)}>
                    <div
                        className={cn(styles.marquee, row % 2 === 1 && styles.marqueeReverse)}
                        style={{ ['--duration' as string]: `${28 + row * 6}s` }}
                    >
                        {[...languages.slice(row * 6), ...languages.slice(0, row * 6), ...languages].map(
                            (language, index) => (
                                <span
                                    key={index}
                                    className="mx-1 shrink-0 rounded-full bg-background px-3 py-1 text-[12.5px] font-medium ring-1 ring-foreground/[0.08]"
                                >
                                    {language}
                                </span>
                            ),
                        )}
                    </div>
                </div>
            ))}
        </div>
    );
}

function ReviewSkeleton() {
    const { t } = useI18n();
    const f = t.home.features;

    return (
        <div aria-hidden="true" className="absolute inset-0 flex flex-col items-center justify-center gap-3 p-6">
            <div className="relative w-full max-w-[220px]">
                <div className="absolute inset-x-3 -top-2 h-full rounded-xl bg-background/60 ring-1 ring-foreground/[0.06]" />
                <div className="relative rounded-xl bg-background p-4 text-center shadow-sm ring-1 ring-foreground/[0.08]">
                    <p lang="de" className="text-lg font-semibold">
                        der Anfang
                    </p>
                    <p className="mt-1 text-[12px] text-muted-foreground">Am Anfang verstand er sehr wenig.</p>
                </div>
            </div>
            <div className="flex gap-2 text-[11.5px] font-medium">
                <span className={cn(chip, 'px-3 py-1')}>{f.reviewAgain}</span>
                <span className="rounded-md bg-foreground px-3 py-1 text-background">{f.reviewGood}</span>
            </div>
        </div>
    );
}

export function Features() {
    const { t } = useI18n();
    const f = t.home.features;

    return (
        <Section id="features">
            <Heading eyebrow={f.eyebrow} title={f.title} titleAccent={f.titleAccent} description={f.description} />
            <div className="mt-14 grid gap-4 md:grid-cols-3">
                <Reveal className="md:col-span-2">
                    <BentoCard icon={Book02Icon} title={f.importTitle} description={f.importBody}>
                        <ImportSkeleton />
                    </BentoCard>
                </Reveal>
                <Reveal delay={80}>
                    <BentoCard icon={Cursor01Icon} title={f.lookupTitle} description={f.lookupBody}>
                        <LookupSkeleton />
                    </BentoCard>
                </Reveal>
                <Reveal>
                    <BentoCard icon={TextFontIcon} title={f.lemmaTitle} description={f.lemmaBody}>
                        <LemmaSkeleton />
                    </BentoCard>
                </Reveal>
                <Reveal delay={80} className="md:col-span-2">
                    <BentoCard icon={HeadphonesIcon} title={f.listenTitle} description={f.listenBody}>
                        <ListenSkeleton />
                    </BentoCard>
                </Reveal>
                <Reveal className="md:col-span-2">
                    <BentoCard icon={Globe02Icon} title={f.languagesTitle} description={f.languagesBody}>
                        <LanguagesSkeleton />
                    </BentoCard>
                </Reveal>
                <Reveal delay={80}>
                    <BentoCard icon={RepeatIcon} title={f.reviewTitle} description={f.reviewBody}>
                        <ReviewSkeleton />
                    </BentoCard>
                </Reveal>
            </div>
        </Section>
    );
}

/* ------------------------------------------------------------------ */
/* Your data                                                           */
/* ------------------------------------------------------------------ */

const EXPORT_SAMPLE = `[
  {
    "word": "reconoce",
    "lemma": "reconocer",
    "language": "es",
    "status": "learning",
    "seen": 14,
    "first_seen": "2026-11-08",
    "context": "Ahora reconoce casi todas las palabras."
  },
  {
    "word": "Anfang",
    "lemma": "Anfang",
    "language": "de",
    "status": "known",
    "seen": 31,
    "first_seen": "2026-10-20",
    "context": "Am Anfang verstand er sehr wenig."
  }
]`;

export function YourData() {
    const { t } = useI18n();
    const d = t.home.data;
    const icons = [ServerStack01Icon, Download04Icon, AiChat02Icon];
    const lightTokens = useCodeTokens(EXPORT_SAMPLE, 'json', 'pierre-light');
    const darkTokens = useCodeTokens(EXPORT_SAMPLE, 'json', 'pierre-dark');

    return (
        <Section id="data">
            <Heading
                eyebrow={d.eyebrow}
                icon={Database01Icon}
                title={d.title}
                titleAccent={d.titleAccent}
                description={d.description}
            />

            <div className="mt-12 grid gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)] lg:gap-12">
                <ol className="flex flex-col gap-3">
                    {d.steps.map((step, index) => (
                        <Reveal key={step.title} delay={index * 80}>
                            <li className="grid h-full grid-cols-[28px_1fr] gap-3 rounded-xl bg-background/60 p-4 ring-1 ring-foreground/[0.07]">
                                <span className="grid size-7 place-items-center rounded-full bg-yellow-400/15 text-yellow-700 ring-1 ring-yellow-500/25 dark:text-yellow-300">
                                    <HugeiconsIcon icon={icons[index] ?? ServerStack01Icon} className="size-3.5" />
                                </span>
                                <div>
                                    <p className="flex items-center gap-2 font-semibold tracking-[-0.01em]">
                                        {step.title}
                                        <span className="rounded-full bg-emerald-500/10 px-1.5 py-px text-[10.5px] font-medium text-emerald-700 dark:text-emerald-300">
                                            {d.available}
                                        </span>
                                    </p>
                                    <p className="mt-1 text-sm leading-relaxed text-muted-foreground">{step.body}</p>
                                </div>
                            </li>
                        </Reveal>
                    ))}
                </ol>

                <Reveal delay={120} className="relative min-w-0">
                    <div
                        aria-hidden="true"
                        className="absolute -inset-10 -z-10 rounded-full bg-yellow-400/15 blur-3xl"
                    />
                    <div className="overflow-hidden rounded-2xl bg-white text-neutral-800 shadow-[0_0_0_1px_rgb(0_0_0/0.08),0_30px_60px_-20px_rgb(0_0_0/0.25)] dark:bg-neutral-950 dark:text-neutral-200 dark:shadow-[0_0_0_1px_rgb(255_255_255/0.08),0_30px_60px_-20px_rgb(0_0_0/0.5)]">
                        <div className="flex items-center gap-2 border-b border-black/[0.06] bg-neutral-50 px-4 py-2.5 font-mono text-[12px] text-neutral-500 dark:border-white/10 dark:bg-transparent dark:text-neutral-400">
                            <HugeiconsIcon icon={Download04Icon} className="size-3.5" />
                            words.json
                        </div>
                        <pre className="overflow-x-auto p-5 font-mono text-[12.5px] leading-relaxed">
                            <code>
                                {EXPORT_SAMPLE.split('\n').map((line, index) => (
                                    <span key={index} className="block">
                                        <span className="mr-5 inline-block w-5 text-right text-neutral-400 select-none dark:text-neutral-600">
                                            {index + 1}
                                        </span>
                                        {lightTokens?.[index] && darkTokens?.[index]
                                            ? lightTokens[index].map((token, position) => (
                                                  <span
                                                      key={position}
                                                      style={{
                                                          color: `light-dark(${token.color}, ${darkTokens[index][position]?.color ?? token.color})`,
                                                      }}
                                                  >
                                                      {token.content}
                                                  </span>
                                              ))
                                            : line}
                                    </span>
                                ))}
                            </code>
                        </pre>
                    </div>
                </Reveal>
            </div>
        </Section>
    );
}

/* ------------------------------------------------------------------ */
/* Roadmap                                                             */
/* ------------------------------------------------------------------ */

export function Roadmap() {
    const { t } = useI18n();
    const roadmap = t.home.roadmap;

    return (
        <Section id="roadmap" bleed={<div aria-hidden="true" className={cn('absolute inset-0 -z-10', styles.dots)} />}>
            <Heading
                eyebrow={roadmap.eyebrow}
                title={roadmap.title}
                titleAccent={roadmap.titleAccent}
                description={roadmap.description}
            />
            <div className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {roadmap.sections.map((section, index) => {
                    const next = ('next' in section ? section.next : undefined) ?? [];

                    return (
                        <Reveal key={section.title} delay={(index % 3) * 80} className="h-full">
                            <div className="flex h-full flex-col gap-4 rounded-2xl border border-foreground/[0.08] bg-card p-6 shadow-[0_1px_2px_rgb(0_0_0/0.04)]">
                                <div className="flex items-center justify-between">
                                    <h3 className="font-semibold tracking-[-0.01em]">{section.title}</h3>
                                    <span
                                        className={cn(
                                            'rounded-full px-2 py-0.5 text-[11px] font-medium',
                                            next.length > 0
                                                ? 'bg-muted text-muted-foreground'
                                                : 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300',
                                        )}
                                    >
                                        {next.length > 0 ? roadmap.inProgress : roadmap.available}
                                    </span>
                                </div>
                                <ul className="flex flex-col gap-2.5 text-sm">
                                    {section.items.map((item) => (
                                        <li key={item} className="flex items-start gap-2.5">
                                            <HugeiconsIcon
                                                icon={CheckmarkCircle02Icon}
                                                className="mt-0.5 size-4 shrink-0 text-emerald-600 dark:text-emerald-400"
                                            />
                                            {item}
                                        </li>
                                    ))}
                                    {next.map((item) => (
                                        <li key={item} className="flex items-start gap-2.5 text-muted-foreground">
                                            <HugeiconsIcon
                                                icon={DashedLineCircleIcon}
                                                className="mt-0.5 size-4 shrink-0 text-foreground/30"
                                            />
                                            {item}
                                        </li>
                                    ))}
                                </ul>
                            </div>
                        </Reveal>
                    );
                })}
            </div>
        </Section>
    );
}

/* ------------------------------------------------------------------ */
/* Pricing teaser                                                      */
/* ------------------------------------------------------------------ */

export function PricingTeaser() {
    const { name } = usePage().props;
    const { t, format } = useI18n();
    const { plans } = t.pricing;
    const lp = useLocalePath();
    const prices = useCloudPrices();
    const cards = [
        { plan: { ...plans.selfHosted, note: '' }, href: GITHUB_URL, featured: false },
        {
            plan: {
                ...plans.cloud,
                price: prices.monthly,
                period: plans.cloud.monthly,
                note: format(plans.cloud.orAnnually, { price: prices.annually }),
            },
            href: DISCORD_URL,
            featured: true,
        },
    ];

    return (
        <Section id="pricing">
            <Heading
                center
                eyebrow={t.nav.pricing}
                title={t.home.pricing.title}
                titleAccent={t.home.pricing.titleAccent}
                description={format(t.home.pricing.description, { name })}
            />
            <div className="mx-auto mt-14 grid max-w-3xl gap-4 md:grid-cols-2">
                {cards.map(({ plan, href, featured }, index) => (
                    <Reveal key={plan.name} delay={index * 80} className="h-full">
                        <div
                            className={cn(
                                'relative flex h-full flex-col rounded-2xl p-7',
                                featured
                                    ? 'bg-card shadow-[0_30px_60px_-24px_rgb(234_179_8/0.35)] ring-2 ring-yellow-400'
                                    : 'border border-foreground/[0.08] bg-card',
                            )}
                        >
                            <p className="text-sm font-semibold">{plan.name}</p>
                            <p className="mt-3 flex flex-wrap items-baseline gap-x-2">
                                <span className="text-4xl font-semibold tracking-[-0.05em]">{plan.price}</span>
                                {plan.period && <span className="text-sm text-muted-foreground">{plan.period}</span>}
                            </p>
                            {plan.note && (
                                <p className="mt-1 text-[13px] text-yellow-700 dark:text-yellow-300">{plan.note}</p>
                            )}
                            <p className="mt-2 text-sm text-muted-foreground">{plan.featuresIntro}</p>
                            <ul className="mt-6 flex flex-1 flex-col gap-2.5">
                                {plan.features.map((feature) => (
                                    <li key={feature} className="flex items-center gap-2.5 text-sm">
                                        <HugeiconsIcon
                                            icon={Tick02Icon}
                                            className={cn(
                                                'size-4 shrink-0',
                                                featured ? 'text-yellow-500' : 'text-emerald-500',
                                            )}
                                        />
                                        {feature}
                                    </li>
                                ))}
                            </ul>
                            <a
                                href={href}
                                className={cn(
                                    'mt-7 text-center text-sm',
                                    featured
                                        ? cn(primaryCta, 'h-11 px-3 text-sm')
                                        : 'inline-flex h-11 items-center justify-center rounded-xl bg-foreground text-[15px] font-medium text-background transition-opacity hover:opacity-90',
                                )}
                            >
                                {plan.cta}
                            </a>
                        </div>
                    </Reveal>
                ))}
            </div>
            <p className="mt-8 text-center text-sm">
                <Link href={lp('/pricing')} className="text-link">
                    {t.home.pricing.compare}
                </Link>
            </p>
        </Section>
    );
}

/* ------------------------------------------------------------------ */
/* Final call to action                                                */
/* ------------------------------------------------------------------ */

export function FinalCta() {
    const { name } = usePage().props;
    const { t, format } = useI18n();

    return (
        <section className="relative isolate overflow-hidden border-t border-foreground/[0.06]">
            <div aria-hidden="true" className="pointer-events-none absolute inset-0 -z-10">
                <div className={cn('absolute inset-x-0 top-0 h-80', styles.lamp)} />
                <div
                    className={cn('absolute top-0 left-1/2 h-px w-[min(640px,80%)] -translate-x-1/2', styles.lampLine)}
                />
                <div className={cn('absolute inset-0', styles.dots)} />
            </div>
            <div className="mx-auto flex max-w-3xl flex-col items-center px-6 py-24 text-center sm:py-32">
                <Reveal>
                    <Illustration name="paper-boat" className={cn('mb-8 w-32 sm:w-40', styles.floatSlow)} />
                </Reveal>
                <Reveal>
                    <h2 className="text-[2.25rem] leading-[1.02] font-semibold tracking-[-0.05em] text-balance sm:text-6xl">
                        {t.cta.title} <span className={styles.gradientText}>{t.cta.titleAccent}</span>
                    </h2>
                </Reveal>
                <Reveal delay={100}>
                    <p className="mt-5 max-w-xl text-[17px] leading-relaxed text-muted-foreground">
                        {format(t.cta.description, { name })}
                    </p>
                </Reveal>
                <Reveal delay={200} className="mt-9 flex flex-wrap justify-center gap-3">
                    <a href={DISCORD_URL} className={primaryCta}>
                        <DiscordLogo className="size-4" />
                        {t.cta.discord}
                    </a>
                    <a href={GITHUB_URL} className={secondaryCta}>
                        <GithubLogo className="size-4" />
                        {t.cta.github}
                    </a>
                </Reveal>
            </div>
        </section>
    );
}
