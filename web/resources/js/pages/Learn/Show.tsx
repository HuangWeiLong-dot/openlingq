import { Link, usePage } from '@inertiajs/react';

import { Faq } from '@/components/faq';
import { Heading, Section, primaryCta, secondaryCta } from '@/components/landing/section';
import { FinalCta } from '@/components/landing/sections';
import { statusClasses, type WordStatus } from '@/components/reader/types';
import MarketingLayout from '@/layouts/marketing-layout';
import { useI18n } from '@/lib/i18n';
import { SAMPLE_SENTENCES } from '@/lib/sample-sentences';
import { capitalize, useLocalePath } from '@/lib/seo';
import { tokenize } from '@/lib/tokenize';
import { cn } from '@/lib/utils';
import type { LearnLanguage, Question } from '@/types/learn';

interface Props {
    language: LearnLanguage;
    languages: LearnLanguage[];
    faq: Question[];
}

// The sample sentence's words, coloured as if half-read: a few known, a few
// being learned, the rest new.
const pattern: WordStatus[] = ['known', 'new', 'known', 'learning', 'known', 'new'];

/** A public page about learning one language, such as /learn/japanese. */
export default function LearnShow({ language, languages, faq }: Props) {
    const { name, auth } = usePage().props;
    const { t, tag, format } = useI18n();
    const lp = useLocalePath();
    const p = t.learnPages.show;
    const local = new Intl.DisplayNames([tag], { type: 'language' });
    const values = { language: language.name, Language: capitalize(language.name, tag), name };

    const words = tokenize(SAMPLE_SENTENCES[language.code] ?? '', language.code);
    let index = 0;

    const notes = [language.spaceless && p.spaceless, language.rtl && p.rtl].filter((note) => note !== false);

    return (
        <MarketingLayout>
            <Section className="sm:py-24">
                <div className="grid items-center gap-12 lg:grid-cols-[1.1fr_1fr]">
                    <div className="flex flex-col gap-6">
                        <p className="font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
                            {capitalize(local.of(language.code) ?? language.name, tag)}
                        </p>
                        <h1 className="text-[2.5rem] leading-[1.02] font-semibold tracking-[-0.05em] text-balance sm:text-6xl">
                            {format(p.title, values)}
                        </h1>
                        <p className="max-w-xl text-[17px] leading-relaxed text-pretty text-muted-foreground">
                            {p.description}
                        </p>
                        <div className="flex flex-wrap gap-3">
                            <Link href={auth.registration ? '/register' : '/login'} className={primaryCta}>
                                {p.start}
                            </Link>
                            <Link href={lp('/docs/quickstart')} className={secondaryCta}>
                                {p.howItWorks}
                            </Link>
                        </div>
                    </div>

                    <figure className="flex flex-col gap-5 rounded-2xl border border-foreground/[0.08] bg-card p-6 shadow-[0_1px_2px_rgb(0_0_0/0.04)] sm:p-8">
                        <figcaption className="text-xs text-muted-foreground">{p.sampleLabel}</figcaption>
                        <p
                            lang={language.code}
                            dir={language.rtl ? 'rtl' : undefined}
                            className="text-2xl leading-[1.9] sm:text-[1.65rem]"
                        >
                            {words.map((token, i) =>
                                token.isWord ? (
                                    <span
                                        key={i}
                                        className={cn(
                                            'rounded-[5px] px-[1px]',
                                            statusClasses[pattern[index++ % pattern.length]],
                                        )}
                                    >
                                        {token.text}
                                    </span>
                                ) : (
                                    <span key={i}>{token.text}</span>
                                ),
                            )}
                        </p>
                        <ul className="flex flex-wrap gap-4 text-xs text-muted-foreground">
                            {(['new', 'learning', 'known'] as const).map((status) => (
                                <li key={status} className="flex items-center gap-1.5">
                                    <span
                                        aria-hidden="true"
                                        className={cn(
                                            'size-3 rounded-[4px] ring-1 ring-foreground/10',
                                            statusClasses[status],
                                        )}
                                    />
                                    {p.legend[status]}
                                </li>
                            ))}
                        </ul>
                    </figure>
                </div>
            </Section>

            <Section>
                <div className="flex flex-col gap-12">
                    <Heading eyebrow={p.stepsEyebrow} title={format(p.stepsTitle, values)} />
                    <ol className="grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
                        {p.steps.map((step, i) => (
                            <li key={step.title} className="flex flex-col gap-2">
                                <span className="font-mono text-xs text-muted-foreground">0{i + 1}</span>
                                <h3 className="font-semibold tracking-tight">{step.title}</h3>
                                <p className="text-sm leading-relaxed text-muted-foreground">{step.text}</p>
                            </li>
                        ))}
                    </ol>
                    {notes.length > 0 && (
                        <div className="grid gap-4 sm:grid-cols-2">
                            {notes.map((note) => (
                                <div key={note.title} className="rounded-2xl border border-foreground/[0.08] p-5">
                                    <h3 className="font-semibold tracking-tight">{note.title}</h3>
                                    <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                                        {format(note.text, values)}
                                    </p>
                                </div>
                            ))}
                        </div>
                    )}
                </div>
            </Section>

            <Section className="sm:py-24">
                <Faq title={format(p.faqTitle, values)} items={faq} />
            </Section>

            <Section className="sm:py-20">
                <nav aria-labelledby="other-languages" className="flex flex-col gap-5">
                    <h2 id="other-languages" className="text-lg font-semibold tracking-tight">
                        {p.others}
                    </h2>
                    <ul className="flex flex-wrap gap-2">
                        {languages
                            .filter((other) => other.code !== language.code)
                            .map((other) => (
                                <li key={other.code}>
                                    <Link
                                        href={lp(`/learn/${other.slug}`)}
                                        className="inline-flex rounded-full border border-foreground/[0.08] px-3 py-1.5 text-sm transition-colors hover:border-foreground/20"
                                    >
                                        {capitalize(local.of(other.code) ?? other.name, tag)}
                                    </Link>
                                </li>
                            ))}
                    </ul>
                </nav>
            </Section>

            <FinalCta />
        </MarketingLayout>
    );
}
