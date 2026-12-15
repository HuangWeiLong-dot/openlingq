import { Link, usePage } from '@inertiajs/react';

import { Section } from '@/components/landing/section';
import { FinalCta } from '@/components/landing/sections';
import MarketingLayout from '@/layouts/marketing-layout';
import { useI18n } from '@/lib/i18n';
import { SAMPLE_SENTENCES } from '@/lib/sample-sentences';
import { capitalize, useLocalePath } from '@/lib/seo';

import type { LearnLanguage } from '@/types/learn';

/** Every language there is a page for, to browse and for search engines to follow. */
export default function LearnIndex({ languages }: { languages: LearnLanguage[] }) {
    const { name } = usePage().props;
    const { t, tag, format } = useI18n();
    const lp = useLocalePath();
    const p = t.learnPages.index;
    const local = new Intl.DisplayNames([tag], { type: 'language' });

    return (
        <MarketingLayout>
            <Section className="sm:py-24">
                <div className="flex flex-col gap-12">
                    <div className="flex max-w-2xl flex-col gap-4">
                        <p className="font-mono text-[11px] tracking-[0.12em] text-muted-foreground uppercase">
                            {p.eyebrow}
                        </p>
                        <h1 className="text-[2.5rem] leading-[1.02] font-semibold tracking-[-0.05em] text-balance sm:text-6xl">
                            {p.title}
                        </h1>
                        <p className="text-[17px] leading-relaxed text-pretty text-muted-foreground">
                            {format(p.description, { name })}
                        </p>
                    </div>

                    <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                        {languages.map((language) => (
                            <li key={language.code}>
                                <Link
                                    href={lp(`/learn/${language.slug}`)}
                                    className="flex h-full flex-col gap-3 rounded-2xl border border-foreground/[0.08] bg-card p-5 shadow-[0_1px_2px_rgb(0_0_0/0.04)] transition-colors hover:border-foreground/20"
                                >
                                    <span className="flex items-baseline justify-between gap-3">
                                        <span className="font-semibold">
                                            {capitalize(local.of(language.code) ?? language.name, tag)}
                                        </span>
                                        <span className="text-xs text-muted-foreground">
                                            {language.spaceless ? p.spaceless : language.rtl ? p.rtl : ''}
                                        </span>
                                    </span>
                                    <span
                                        lang={language.code}
                                        dir={language.rtl ? 'rtl' : undefined}
                                        className="line-clamp-2 text-sm leading-relaxed text-muted-foreground"
                                    >
                                        {SAMPLE_SENTENCES[language.code]}
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                </div>
            </Section>
            <FinalCta />
        </MarketingLayout>
    );
}
