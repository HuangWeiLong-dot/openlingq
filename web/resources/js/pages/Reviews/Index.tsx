import { Link, router } from '@inertiajs/react';
import { Volume2Icon } from '@/components/icons';
import { useCallback, useEffect, useState } from 'react';

import { Illustration } from '@/components/illustration';
import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InsetCard } from '@/components/ui/inset-card';
import { Kbd } from '@/components/ui/kbd';
import { Progress } from '@/components/ui/progress';
import AppLayout from '@/layouts/app-layout';
import { save } from '@/lib/api';
import { useI18n } from '@/lib/i18n';

interface Card {
    id: number;
    language: string;
    text: string;
    meaning: string | null;
    context: string | null;
    srs_reps: number;
}

const ratings = [
    { value: 1, key: '1', name: 'again', variant: 'destructive' },
    { value: 2, key: '2', name: 'hard', variant: 'outline' },
    { value: 3, key: '3', name: 'good', variant: 'default' },
    { value: 4, key: '4', name: 'easy', variant: 'outline' },
] as const;

/** Highlights the word in the sentence it was saved from. */
function Context({ context, word }: { context: string; word: string }) {
    const index = context.toLowerCase().indexOf(word.toLowerCase());
    if (index < 0) {
        return <>{context}</>;
    }

    return (
        <>
            {context.slice(0, index)}
            <mark className="rounded bg-amber-400/35 px-0.5 text-foreground">
                {context.slice(index, index + word.length)}
            </mark>
            {context.slice(index + word.length)}
        </>
    );
}

export default function Index({ cards }: { cards: Card[] }) {
    const { t, plural } = useI18n();
    const [queue, setQueue] = useState(cards);
    const [revealed, setRevealed] = useState(false);
    const [done, setDone] = useState(0);
    const card = queue[0];
    const total = cards.length;

    const rate = useCallback(
        (rating: number) => {
            if (!card) {
                return;
            }
            void save('POST', '/reviews', { term_id: card.id, rating });
            setRevealed(false);
            setQueue((rest) => {
                const [, ...others] = rest;
                // Forgotten cards come back at the end of this session.
                return rating === 1 ? [...others, card] : others;
            });
            if (rating !== 1) {
                setDone((n) => n + 1);
            }
        },
        [card],
    );

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if (!card) {
                return;
            }
            if (!revealed && (event.key === ' ' || event.key === 'Enter')) {
                event.preventDefault();
                setRevealed(true);
            } else if (revealed && ['1', '2', '3', '4'].includes(event.key)) {
                rate(Number(event.key));
            } else if (revealed && event.key === ' ') {
                event.preventDefault();
                rate(3);
            }
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    }, [card, revealed, rate]);

    useEffect(() => {
        if (total > 0 && !card) {
            router.reload({ only: ['reviews', 'onboarding'] });
        }
    }, [card, total]);

    if (!card) {
        return (
            <AppLayout title={t.app.nav.review}>
                <Empty className="mx-auto max-w-lg">
                    <EmptyHeader>
                        <EmptyMedia>
                            <Illustration name={total > 0 ? 'star' : 'moon'} className="w-24 rotate-6" />
                        </EmptyMedia>
                        <EmptyTitle>{total > 0 ? t.app.review.finished : t.app.review.nothingDue}</EmptyTitle>
                        <EmptyDescription>
                            {total > 0 ? plural(t.app.review.finishedHint, total) : t.app.review.nothingDueHint}
                        </EmptyDescription>
                    </EmptyHeader>
                    <EmptyContent>
                        <Button variant="outline" nativeButton={false} render={<Link href="/lessons" />}>
                            {t.app.review.keepReading}
                        </Button>
                    </EmptyContent>
                </Empty>
            </AppLayout>
        );
    }

    return (
        <AppLayout title={t.app.nav.review}>
            <div className="mx-auto flex w-full max-w-xl flex-col gap-4">
                <div className="flex items-center gap-3 text-sm text-muted-foreground">
                    <Progress value={(done / total) * 100} className="flex-1" />
                    <span className="tabular-nums">
                        {done}/{total}
                    </span>
                </div>

                <InsetCard
                    title={
                        <span lang={card.language} className="flex items-center gap-2 text-3xl wrap-anywhere">
                            {card.text}
                            {'speechSynthesis' in window && (
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    aria-label={t.app.reader.listen}
                                    onClick={() => {
                                        const u = new SpeechSynthesisUtterance(card.text);
                                        u.lang = card.language;
                                        speechSynthesis.speak(u);
                                    }}
                                >
                                    <Volume2Icon />
                                </Button>
                            )}
                        </span>
                    }
                    description={card.srs_reps === 0 ? t.app.review.newCard : undefined}
                    footer={
                        <span className="flex w-full items-center justify-center gap-2">
                            <Kbd>{revealed ? '1–4' : t.app.review.space}</Kbd>
                            {revealed ? t.app.review.rateHint : t.app.review.revealHint}
                        </span>
                    }
                >
                    {card.context && (
                        <p lang={card.language} className="text-lg leading-relaxed">
                            <Context context={card.context} word={card.text} />
                        </p>
                    )}

                    {revealed ? (
                        <>
                            <p className="rounded-lg bg-muted/60 px-3 py-2 text-base">
                                {card.meaning || (
                                    <span className="text-muted-foreground">{t.app.review.noMeaning}</span>
                                )}
                            </p>
                            <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                                {ratings.map((r) => (
                                    <Button key={r.value} size="lg" variant={r.variant} onClick={() => rate(r.value)}>
                                        {t.app.review.ratings[r.name]}
                                    </Button>
                                ))}
                            </div>
                        </>
                    ) : (
                        <Button size="lg" onClick={() => setRevealed(true)}>
                            {t.app.review.reveal}
                        </Button>
                    )}
                </InsetCard>
            </div>
        </AppLayout>
    );
}
