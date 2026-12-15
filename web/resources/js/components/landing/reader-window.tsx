import { ArrowRight02Icon, Book02Icon, LinkSquare02Icon, News01Icon, Mic01Icon } from '@hugeicons/core-free-icons';
import { HugeiconsIcon } from '@hugeicons/react';
import { useMemo, useState } from 'react';

import { NumberTicker } from '@/components/affect/number-ticker';
import { SegmentedControl } from '@/components/affect/segmented-control';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';

import styles from './landing.module.css';

type Status = 'new' | 'learning' | 'known';

interface Sample {
    name: string;
    title: string;
    /** Split into words by Intl.Segmenter, or at each | when given. */
    text: string;
    new: string[];
    learning: string[];
    /** A word form of the text and its dictionary form, for the lemma card. */
    lemma: [string, string];
}

/** Short stories about reading every day. Words not listed start as known. */
const SAMPLES = {
    es: {
        name: 'Español',
        title: 'El tren de las ocho',
        text: 'Cada mañana, Lucía lee un artículo en el tren. Al principio entendía muy poco. Ahora reconoce casi todas las palabras, y las nuevas ya no le dan miedo.',
        new: ['entendía', 'reconoce', 'miedo'],
        learning: ['artículo', 'principio', 'nuevas'],
        lemma: ['reconoce', 'reconocer'],
    },
    fr: {
        name: 'Français',
        title: 'Le train de huit heures',
        text: 'Chaque matin, Léa lit un article dans le train. Au début, elle comprenait très peu. Maintenant, elle reconnaît presque tous les mots, et les nouveaux ne lui font plus peur.',
        new: ['comprenait', 'reconnaît', 'peur'],
        learning: ['début', 'presque', 'nouveaux'],
        lemma: ['reconnaît', 'reconnaître'],
    },
    de: {
        name: 'Deutsch',
        title: 'Der Zug um acht',
        text: 'Jeden Morgen liest Lukas einen Artikel im Zug. Am Anfang verstand er sehr wenig. Jetzt erkennt er fast jedes Wort, und neue Wörter machen ihm keine Angst mehr.',
        new: ['verstand', 'erkennt', 'angst'],
        learning: ['artikel', 'anfang', 'wörter'],
        lemma: ['erkennt', 'erkennen'],
    },
    it: {
        name: 'Italiano',
        title: 'Il treno delle otto',
        text: 'Ogni mattina, Lucia legge un articolo sul treno. Prima capiva molto poco. Ora riconosce quasi tutte le parole, e quelle nuove non le fanno più paura.',
        new: ['capiva', 'riconosce', 'paura'],
        learning: ['articolo', 'quasi', 'nuove'],
        lemma: ['riconosce', 'riconoscere'],
    },
    ja: {
        name: '日本語',
        title: '八時の電車',
        // Intl.Segmenter splits kana-heavy Japanese poorly, so the words are marked by hand.
        text: '毎朝|、|ゆい|は|電車|で|記事|を|読みます|。|最初|は|ほとんど|分かりません|でした|。|今|は|ほとんど|の|言葉|が|分かります|。',
        new: ['記事', '最初'],
        learning: ['電車', '言葉'],
        lemma: ['読みます', '読む'],
    },
} satisfies Record<string, Sample>;

type SampleCode = keyof typeof SAMPLES;

const STYLES: Record<Status, string> = {
    new: 'bg-sky-500/15 shadow-sky-500/15 text-sky-950 dark:text-sky-100',
    learning:
        'bg-yellow-300/50 shadow-yellow-300/50 text-yellow-950 dark:bg-yellow-400/20 dark:shadow-yellow-400/20 dark:text-yellow-100',
    known: 'shadow-transparent hover:bg-muted hover:shadow-muted',
};

const LESSON_ICONS = [News01Icon, Book02Icon, Mic01Icon];

function segment(code: string, text: string) {
    if (text.includes('|')) {
        return text.split('|').map((part, index) => ({ segment: part, index, isWordLike: /\p{L}/u.test(part) }));
    }

    return Array.from(new Intl.Segmenter(code, { granularity: 'word' }).segment(text), (part) => ({
        segment: part.segment,
        index: part.index,
        isWordLike: part.isWordLike ?? false,
    }));
}

function initialStatuses(sample: Sample): Record<string, Status> {
    return Object.fromEntries([
        ...sample.new.map((word) => [word, 'new'] as const),
        ...sample.learning.map((word) => [word, 'learning'] as const),
    ]);
}

/**
 * The hero's product window: a lesson whose words you can click, the way the
 * reader will work. The selected word's panel sets its status, for every
 * occurrence in the text.
 */
export function ReaderWindow() {
    const { t, format, locale, tag } = useI18n();
    const r = t.home.reader;
    const [code, setCode] = useState<SampleCode>(locale === 'es' ? 'fr' : 'es');
    const sample: Sample = SAMPLES[code];
    const [statuses, setStatuses] = useState(() => initialStatuses(sample));
    const [selected, setSelected] = useState<string | null>(sample.new[0] ?? null);

    const segments = useMemo(() => segment(code, sample.text), [code, sample.text]);
    const key = (word: string) => word.toLocaleLowerCase(code);
    const statusOf = (word: string): Status => statuses[key(word)] ?? 'known';
    const words = segments.filter((part) => part.isWordLike).map((part) => part.segment);
    const knownUnique = new Set(words.map(key).filter((word) => statusOf(word) === 'known')).size;
    const coverage = words.filter((word) => statusOf(word) === 'known').length / words.length;

    const choose = (next: SampleCode) => {
        setCode(next);
        setStatuses(initialStatuses(SAMPLES[next]));
        setSelected(SAMPLES[next].new[0] ?? null);
    };

    const setStatus = (word: string, status: Status) => setStatuses({ ...statuses, [key(word)]: status });

    return (
        <div className="relative">
            <div className="overflow-hidden rounded-2xl bg-background text-left shadow-[0_0_0_1px_var(--border),0_30px_80px_-24px_rgb(0_0_0/0.25)] dark:shadow-[0_0_0_1px_rgb(255_255_255/0.1),0_30px_80px_-24px_rgb(0_0_0/0.8)]">
                <div className="flex h-12 items-center gap-3 border-b border-foreground/[0.06] px-4">
                    <div aria-hidden="true" className="hidden gap-1.5 sm:flex">
                        {[0, 1, 2].map((dot) => (
                            <span key={dot} className="size-2.5 rounded-full bg-foreground/15" />
                        ))}
                    </div>
                    <p className="hidden text-[13px] text-muted-foreground sm:block">{r.window}</p>
                    <div className="ml-auto max-w-full overflow-x-auto">
                        <SegmentedControl<SampleCode>
                            aria-label={r.choose}
                            size="sm"
                            value={code}
                            onChange={choose}
                            options={(Object.keys(SAMPLES) as SampleCode[]).map((value) => ({
                                value,
                                label: <span lang={value}>{SAMPLES[value].name}</span>,
                            }))}
                        />
                    </div>
                </div>

                <div className="grid md:grid-cols-[190px_minmax(0,1fr)_250px]">
                    <aside className="hidden border-r border-foreground/[0.06] bg-muted/30 p-3 md:block">
                        <p className="px-2 pb-2 font-mono text-[10.5px] tracking-[0.12em] text-muted-foreground uppercase">
                            {r.library}
                        </p>
                        <ul className="flex flex-col gap-1">
                            {r.lessons.map((lesson, index) => (
                                <li
                                    key={lesson.title}
                                    className={cn(
                                        'flex items-start gap-2.5 rounded-lg px-2 py-2',
                                        index === 0 && 'bg-background shadow-xs ring-1 ring-foreground/[0.06]',
                                    )}
                                >
                                    <HugeiconsIcon
                                        icon={LESSON_ICONS[index] ?? News01Icon}
                                        className="mt-0.5 size-4 shrink-0 text-muted-foreground"
                                        strokeWidth={1.5}
                                    />
                                    <span className="min-w-0">
                                        <span className="block truncate text-[13px] font-medium">
                                            {index === 0 ? sample.title : lesson.title}
                                        </span>
                                        <span className="block text-[11px] text-muted-foreground">{lesson.kind}</span>
                                        <span className="mt-1.5 block h-1 w-24 overflow-hidden rounded-full bg-foreground/[0.07]">
                                            <span
                                                className="block h-full rounded-full bg-yellow-400"
                                                style={{ width: `${[Math.round(coverage * 100), 35, 10][index]}%` }}
                                            />
                                        </span>
                                    </span>
                                </li>
                            ))}
                        </ul>
                    </aside>

                    <article className="p-6 sm:p-8">
                        <h3 lang={code} className="text-lg font-semibold tracking-tight">
                            {sample.title}
                        </h3>
                        <p lang={code} className="mt-4 text-[17px] leading-[2.1] sm:text-lg">
                            {segments.map((part) =>
                                part.isWordLike ? (
                                    <button
                                        key={part.index}
                                        type="button"
                                        onClick={() => setSelected(part.segment)}
                                        aria-pressed={selected !== null && key(selected) === key(part.segment)}
                                        aria-label={format(r.status, {
                                            word: part.segment,
                                            status: r[statusOf(part.segment)],
                                        })}
                                        className={cn(
                                            // The highlight is a shadow, not padding, so punctuation stays snug.
                                            'rounded-[3px] shadow-[0_0_0_3px] transition-colors aria-pressed:outline-2 aria-pressed:outline-offset-[3px] aria-pressed:outline-yellow-500',
                                            STYLES[statusOf(part.segment)],
                                        )}
                                    >
                                        {part.segment}
                                    </button>
                                ) : (
                                    <span key={part.index}>{part.segment}</span>
                                ),
                            )}
                        </p>
                    </article>

                    <aside className="flex flex-col gap-5 border-t border-foreground/[0.06] p-5 md:border-t-0 md:border-l">
                        <div>
                            <p className="font-mono text-[10.5px] tracking-[0.12em] text-muted-foreground uppercase">
                                {r.selected}
                            </p>
                            {selected ? (
                                <div className="mt-3 flex flex-col gap-3">
                                    <p lang={code} className="text-2xl font-semibold tracking-tight">
                                        {selected}
                                    </p>
                                    <div className="flex flex-col gap-1.5">
                                        <p className="text-[12px] text-muted-foreground">{r.setStatus}</p>
                                        <div className="flex flex-wrap gap-1">
                                            {(['new', 'learning', 'known'] as const).map((status) => (
                                                <button
                                                    key={status}
                                                    type="button"
                                                    aria-pressed={statusOf(selected) === status}
                                                    onClick={() => setStatus(selected, status)}
                                                    className={cn(
                                                        'rounded-md px-2 py-1 text-[11.5px] font-medium shadow-none ring-1 ring-foreground/10 transition-colors',
                                                        statusOf(selected) === status
                                                            ? cn(
                                                                  STYLES[status],
                                                                  status === 'known' &&
                                                                      'bg-foreground text-background hover:bg-foreground',
                                                              )
                                                            : 'text-muted-foreground hover:bg-muted',
                                                    )}
                                                >
                                                    {r[status]}
                                                </button>
                                            ))}
                                        </div>
                                    </div>
                                    <a
                                        href={`https://${locale}.wiktionary.org/wiki/${encodeURIComponent(key(selected))}`}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="text-link inline-flex items-center gap-1 text-[13px]"
                                    >
                                        {r.lookup}
                                        <HugeiconsIcon icon={LinkSquare02Icon} className="size-3.5" />
                                    </a>
                                </div>
                            ) : (
                                <p className="mt-3 text-sm text-muted-foreground">{r.none}</p>
                            )}
                        </div>

                        <dl className="mt-auto grid grid-cols-2 gap-3 border-t border-foreground/[0.06] pt-4 text-[12px]">
                            <div>
                                <dt className="text-muted-foreground">{r.knownWords}</dt>
                                <dd className="mt-0.5 text-xl font-semibold tracking-tight tabular-nums">
                                    <NumberTicker value={knownUnique} locale={tag} />
                                </dd>
                            </div>
                            <div>
                                <dt className="text-muted-foreground">{r.coverage}</dt>
                                <dd className="mt-0.5 text-xl font-semibold tracking-tight tabular-nums">
                                    <NumberTicker value={coverage} locale={tag} format={{ style: 'percent' }} />
                                </dd>
                            </div>
                        </dl>
                    </aside>
                </div>
            </div>

            <div
                aria-hidden="true"
                className={cn(
                    'absolute bottom-10 -left-20 hidden w-52 rounded-xl bg-background/90 p-3 text-left shadow-lg ring-1 ring-foreground/[0.08] backdrop-blur xl:block',
                    styles.float,
                )}
            >
                <p className="text-[11px] text-muted-foreground">{t.home.features.lemmaTitle}</p>
                <p lang={code} className="mt-1.5 flex items-center gap-2 text-[13px] font-medium">
                    {sample.lemma[0]}
                    <HugeiconsIcon icon={ArrowRight02Icon} className="size-3.5 text-yellow-600" />
                    <span className="rounded-md bg-yellow-300/40 px-1.5 dark:bg-yellow-400/20">{sample.lemma[1]}</span>
                </p>
            </div>

            <div
                aria-hidden="true"
                className={cn(
                    'absolute right-10 -bottom-16 hidden w-56 rounded-xl bg-background/90 p-3 text-left shadow-lg ring-1 ring-foreground/[0.08] backdrop-blur xl:block',
                    styles.floatSlow,
                )}
            >
                <p className="text-[11px] text-muted-foreground">
                    {format(t.home.features.reviewDue, { count: sample.learning.length })}
                </p>
                <ul lang={code} className="mt-2 flex flex-wrap gap-1.5">
                    {sample.learning.map((word) => (
                        <li key={word} className={cn('rounded-md px-1.5 py-0.5 text-[12.5px]', STYLES.learning)}>
                            {word}
                        </li>
                    ))}
                </ul>
            </div>
        </div>
    );
}
