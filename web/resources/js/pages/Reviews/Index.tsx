import { Link, router } from '@inertiajs/react';
import { CheckIcon, Trash2Icon, Volume2Icon } from '@/components/icons';
import { useCallback, useEffect, useState } from 'react';

import { Illustration } from '@/components/illustration';
import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Input } from '@/components/ui/input';
import { InsetCard } from '@/components/ui/inset-card';
import { Kbd } from '@/components/ui/kbd';
import { Progress } from '@/components/ui/progress';
import AppLayout from '@/layouts/app-layout';
import { ApiError, save } from '@/lib/api';
import { useI18n } from '@/lib/i18n';

interface MinedSentence {
    id: number;
    text: string;
    phrase: string;
    translation: string | null;
    own: boolean;
}

interface Card {
    id: number;
    language: string;
    text: string;
    meaning: string | null;
    context: string | null;
    srs_reps: number;
    sentences?: MinedSentence[];
}

/** The mined sentence to practise with: each review takes the next one. */
function sentenceFor(card: Card): MinedSentence | null {
    const sentences = [...(card.sentences ?? [])].sort((a, b) => a.id - b.id);

    return sentences.length > 0 ? sentences[card.srs_reps % sentences.length] : null;
}

/** The sentence with its phrase hidden (step two), or highlighted once checked. */
function Cloze({ sentence, revealed }: { sentence: MinedSentence; revealed: boolean }) {
    const at = sentence.text.indexOf(sentence.phrase);
    if (at < 0) {
        return <>{sentence.text}</>;
    }

    return (
        <>
            {sentence.text.slice(0, at)}
            {revealed ? (
                <mark className="rounded bg-amber-400/35 px-0.5 text-foreground">{sentence.phrase}</mark>
            ) : (
                <span
                    aria-label="…"
                    className="mx-0.5 inline-block border-b-2 border-foreground/40 align-baseline"
                    style={{ width: `${Math.max(3, sentence.phrase.length)}ch` }}
                />
            )}
            {sentence.text.slice(at + sentence.phrase.length)}
        </>
    );
}

/** Step three: reuse the phrase in a sentence of your own, which joins the card. */
function YourTurn({ card }: { card: Card }) {
    const { t, format } = useI18n();
    const [text, setText] = useState('');
    const [error, setError] = useState<string | null>(null);
    const [added, setAdded] = useState(false);

    if (added) {
        return (
            <p className="flex items-center gap-1.5 text-sm text-muted-foreground">
                <CheckIcon className="size-4" />
                {t.app.review.added}
            </p>
        );
    }

    return (
        <form
            className="flex flex-col gap-2"
            onSubmit={async (event) => {
                event.preventDefault();
                setError(null);
                try {
                    await save('POST', '/sentences', {
                        language: card.language,
                        text: card.text,
                        sentence: text,
                        own: true,
                    });
                    setAdded(true);
                } catch (failure) {
                    const body =
                        failure instanceof ApiError
                            ? (failure.body as { errors?: Record<string, string[]>; message?: string })
                            : null;
                    setError(body?.errors?.sentence?.[0] ?? body?.message ?? String(failure));
                }
            }}
        >
            <span className="flex flex-col gap-0.5">
                <span className="text-sm font-medium">{t.app.review.yourTurn}</span>
                <span className="text-xs text-muted-foreground">
                    {format(t.app.review.yourTurnHint, { phrase: card.text })}
                </span>
            </span>
            <span className="flex gap-2">
                <Input
                    lang={card.language}
                    value={text}
                    onChange={(event) => setText(event.target.value)}
                    placeholder={t.app.review.yourSentence}
                    aria-label={t.app.review.yourSentence}
                    aria-invalid={error ? true : undefined}
                />
                <Button type="submit" variant="outline" disabled={!text.trim()}>
                    {t.app.review.addSentence}
                </Button>
            </span>
            {error && <p className="text-sm text-destructive">{error}</p>}
        </form>
    );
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
    const sentence = card ? sentenceFor(card) : null;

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
            if (!card || event.target instanceof HTMLInputElement) {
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

                {sentence ? (
                    <InsetCard
                        title={t.app.review.cloze}
                        description={t.app.review.clozeHint}
                        footer={
                            <span className="flex w-full items-center justify-center gap-2">
                                <Kbd>{revealed ? '1–4' : t.app.review.space}</Kbd>
                                {revealed ? t.app.review.rateHint : t.app.review.check}
                            </span>
                        }
                    >
                        <p lang={card.language} className="text-2xl leading-relaxed text-pretty">
                            <Cloze sentence={sentence} revealed={revealed} />
                        </p>
                        {sentence.translation && <p className="text-muted-foreground">{sentence.translation}</p>}

                        {revealed ? (
                            <>
                                <p className="rounded-lg bg-muted/60 px-3 py-2 text-base">
                                    <span lang={card.language} className="font-medium">
                                        {card.text}
                                    </span>
                                    {card.meaning && <span className="text-muted-foreground"> · {card.meaning}</span>}
                                </p>
                                <YourTurn key={card.id} card={card} />
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    className="self-start text-muted-foreground"
                                    onClick={() => {
                                        void save('DELETE', `/sentences/${sentence.id}`);
                                        setQueue((rest) =>
                                            rest.map((c) =>
                                                c.id === card.id
                                                    ? {
                                                          ...c,
                                                          sentences: c.sentences?.filter((m) => m.id !== sentence.id),
                                                      }
                                                    : c,
                                            ),
                                        );
                                    }}
                                >
                                    <Trash2Icon />
                                    {t.app.review.removeSentence}
                                </Button>
                                <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                                    {ratings.map((r) => (
                                        <Button
                                            key={r.value}
                                            size="lg"
                                            variant={r.variant}
                                            onClick={() => rate(r.value)}
                                        >
                                            {t.app.review.ratings[r.name]}
                                        </Button>
                                    ))}
                                </div>
                            </>
                        ) : (
                            <Button size="lg" onClick={() => setRevealed(true)}>
                                {t.app.review.check}
                            </Button>
                        )}
                    </InsetCard>
                ) : (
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
                                        <Button
                                            key={r.value}
                                            size="lg"
                                            variant={r.variant}
                                            onClick={() => rate(r.value)}
                                        >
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
                )}
            </div>
        </AppLayout>
    );
}
