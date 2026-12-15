import { Link, router, usePoll } from '@inertiajs/react';
import {
    AlertCircleIcon,
    CheckCheckIcon,
    ChevronLeftIcon,
    ChevronRightIcon,
    ExternalLinkIcon,
    Trash2Icon,
} from '@/components/icons';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { LessonText, statusOf, type TokenizedSentence } from '@/components/reader/lesson-text';
import { audioPlayer, MediaControls, useSentenceSync, useYouTube, type Player } from '@/components/reader/media';
import type { Selection, Sentence, TermView, WordStatus } from '@/components/reader/types';
import { changeFor, draftOf, WordPanel, type WordChange, type WordDraft } from '@/components/reader/word-panel';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Drawer, DrawerContent, DrawerTitle } from '@/components/ui/drawer';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InsetCard } from '@/components/ui/inset-card';
import { Progress } from '@/components/ui/progress';
import { Spinner } from '@/components/ui/spinner';
import { useIsMobile } from '@/hooks/use-mobile';
import AppLayout from '@/layouts/app-layout';
import { save } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { tokenize } from '@/lib/tokenize';
import { cn } from '@/lib/utils';
import type { Language } from '@/types/inertia';

interface Lesson {
    id: number;
    title: string;
    language: string;
    kind: 'text' | 'article' | 'book' | 'youtube' | 'audio';
    status: 'ready' | 'processing' | 'failed';
    error: string | null;
    source_url: string | null;
    youtube_id: string | null;
    completed_at: string | null;
    course?: { id: number; title: string } | null;
}

interface Neighbour {
    id: number;
    title: string;
}

interface Props {
    lesson: Lesson;
    sentences: Sentence[];
    terms: TermView[];
    language: Language;
    hasAudio: boolean;
    previous: Neighbour | null;
    next: Neighbour | null;
}

export default function Show(props: Props) {
    const { lesson } = props;
    const { t } = useI18n();

    return (
        <AppLayout
            title={lesson.title}
            parent={
                lesson.course ? <Link href={`/courses/${lesson.course.id}`}>{lesson.course.title}</Link> : undefined
            }
            actions={
                <>
                    {lesson.source_url && (
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            nativeButton={false}
                            render={<a href={lesson.source_url} target="_blank" rel="noreferrer" />}
                            aria-label={t.app.reader.source}
                        >
                            <ExternalLinkIcon />
                        </Button>
                    )}
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={t.app.reader.delete}
                        onClick={() => confirm(t.app.reader.deleteConfirm) && router.delete(`/lessons/${lesson.id}`)}
                    >
                        <Trash2Icon />
                    </Button>
                </>
            }
        >
            {lesson.status === 'processing' && <Processing />}
            {lesson.status === 'failed' && (
                <Alert variant="destructive" className="mx-auto max-w-2xl">
                    <AlertCircleIcon />
                    <AlertTitle>{t.app.reader.failed}</AlertTitle>
                    <AlertDescription>{lesson.error}</AlertDescription>
                </Alert>
            )}
            {lesson.status === 'ready' && <Reader {...props} />}
        </AppLayout>
    );
}

function Processing() {
    const { t } = useI18n();
    usePoll(2500);

    return (
        <Empty className="mx-auto max-w-lg">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <Spinner size={20} />
                </EmptyMedia>
                <EmptyTitle>{t.app.reader.processing}</EmptyTitle>
                <EmptyDescription>{t.app.reader.processingHint}</EmptyDescription>
            </EmptyHeader>
        </Empty>
    );
}

function Reader({ lesson, sentences, terms: initialTerms, language, hasAudio, previous, next }: Props) {
    const { t, format, number } = useI18n();
    // Below lg the side panel is hidden, so the word opens in a bottom drawer instead.
    const isMobile = useIsMobile(1024);
    const [terms, setTerms] = useState(() => new Map(initialTerms.map((term) => [term.text, term])));
    const [selection, setSelection] = useState<Selection | null>(null);
    const [completed, setCompleted] = useState(lesson.completed_at !== null);
    const joiner = language.spaceless ? '' : ' ';
    const timed = sentences.some((s) => s.start_ms !== null);

    const tokenized: TokenizedSentence[] = useMemo(
        () => sentences.map((sentence) => ({ sentence, tokens: tokenize(sentence.text, lesson.language) })),
        [sentences, lesson.language],
    );
    const phrases = useMemo(
        () =>
            [...terms.values()].filter(
                (term) => tokenize(term.text, lesson.language).filter((token) => token.isWord).length > 1,
            ),
        [terms, lesson.language],
    );
    const uniqueWords = useMemo(() => {
        const keys = new Set<string>();
        tokenized.forEach((s) => s.tokens.forEach((token) => token.isWord && keys.add(token.key)));

        return [...keys];
    }, [tokenized]);
    const newWords = uniqueWords.filter((key) => statusOf(terms, key) === 'new');
    const knownShare = uniqueWords.length
        ? Math.round(
              ((uniqueWords.length -
                  newWords.length -
                  uniqueWords.filter((k) => statusOf(terms, k) === 'learning').length) /
                  uniqueWords.length) *
                  100,
          )
        : 0;

    // Media...
    const audioRef = useRef<HTMLAudioElement>(null);
    const videoRef = useRef<HTMLDivElement>(null);
    const [audio, setAudio] = useState<Player | null>(null);
    const youtube = useYouTube(lesson.youtube_id, videoRef);
    const player = hasAudio ? audio : youtube;
    const sync = useSentenceSync(player, sentences);
    useEffect(() => {
        if (hasAudio && audioRef.current) {
            setAudio(audioPlayer(audioRef.current));
        }
    }, [hasAudio]);
    useEffect(() => {
        if (sync.active !== null) {
            document
                .querySelector(`[data-sentence="${sync.active}"]`)
                ?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
        }
    }, [sync.active]);

    const selected = selection ? tokenized[selection.sentence] : null;
    const selectedText = selected
        ? selected.tokens
              .slice(selection!.start, selection!.end + 1)
              .filter((token) => token.isWord)
              .map((token) => token.key)
              .join(joiner)
        : '';
    const selectedTerm = terms.get(selectedText);
    // The selection as the sentence writes it, punctuation and case included.
    const selectedPhrase = selected
        ? selected.tokens
              .slice(selection!.start, selection!.end + 1)
              .map((token) => token.text)
              .join('')
        : '';
    // What is typed in the word panel, so the status keys save it too.
    const [edit, setEdit] = useState<(WordDraft & { text: string }) | null>(null);
    const draft: WordDraft = edit && edit.text === selectedText ? edit : draftOf(selectedTerm);
    const drawerOpen = isMobile && !!selectedText;

    useEffect(() => {
        const word = drawerOpen ? document.querySelector('[data-selected]') : null;
        if (!word) {
            return;
        }
        // Keep the tapped word in sight between the header (or the sticky video) and the drawer.
        const top = (lesson.youtube_id ? videoRef.current?.getBoundingClientRect().bottom : undefined) ?? 56;
        const rect = word.getBoundingClientRect();
        if (rect.top < top || rect.bottom > window.innerHeight * 0.4) {
            window.scrollBy({ top: rect.top - top - 16, behavior: 'smooth' });
        }
    }, [drawerOpen, selection, lesson.youtube_id]);
    const selectedStatus: WordStatus = selectedTerm?.status ?? 'new';

    const select = useCallback((next: Selection, extend: boolean) => {
        setSelection((current) => {
            if (extend && current && current.sentence === next.sentence) {
                return {
                    sentence: next.sentence,
                    start: Math.min(current.start, next.start),
                    end: Math.max(current.end, next.end),
                };
            }
            if (
                current &&
                current.sentence === next.sentence &&
                current.start === next.start &&
                current.end === next.end
            ) {
                return null;
            }

            return next;
        });
    }, []);

    const update = useCallback(
        async (text: string, change: WordChange) => {
            const current = terms.get(text);
            const optimistic: TermView = {
                id: current?.id ?? 0,
                text,
                status: change.status,
                meaning: change.meaning === undefined ? (current?.meaning ?? null) : change.meaning || null,
                lemma: change.lemma === undefined ? (current?.lemma ?? null) : change.lemma || null,
            };
            setTerms((map) => new Map(map).set(text, optimistic));
            setEdit(null);

            const saved = await save<TermView>('POST', '/terms', {
                language: lesson.language,
                text,
                status: change.status,
                meaning: change.meaning,
                lemma: change.lemma,
                context: selected?.sentence.text ?? null,
            });
            if (saved) {
                setTerms((map) => {
                    const copy = new Map(map).set(saved.text, saved);
                    if (saved.lemma) {
                        // Other forms of the same lemma share its status...
                        for (const [key, term] of copy) {
                            if (term.lemma === saved.lemma || key === saved.lemma) {
                                copy.set(key, { ...term, status: saved.status });
                            }
                        }
                    }

                    return copy;
                });
            }
        },
        [terms, lesson.language, selected],
    );

    const forget = useCallback(
        async (text: string) => {
            const term = terms.get(text);
            setTerms((map) => {
                const copy = new Map(map);
                copy.delete(text);

                return copy;
            });
            if (term?.id) {
                await save('DELETE', `/terms/${term.id}`);
            }
        },
        [terms],
    );

    const mine = useCallback(
        async (text: string, translation: string) => {
            if (!selected) {
                return false;
            }
            const current = terms.get(text);
            if (!current || current.status !== 'learning') {
                setTerms((map) =>
                    new Map(map).set(text, {
                        id: current?.id ?? 0,
                        text,
                        status: 'learning',
                        meaning: current?.meaning ?? null,
                        lemma: current?.lemma ?? null,
                    }),
                );
            }
            try {
                const mined = await save<{ term: TermView }>('POST', '/sentences', {
                    language: lesson.language,
                    text,
                    sentence: selected.sentence.text,
                    phrase: selectedPhrase,
                    translation,
                });
                if (mined) {
                    setTerms((map) => new Map(map).set(mined.term.text, mined.term));
                }

                return true;
            } catch {
                setTerms((map) => {
                    const copy = new Map(map);
                    if (current) {
                        copy.set(text, current);
                    } else {
                        copy.delete(text);
                    }

                    return copy;
                });

                return false;
            }
        },
        [terms, selected, selectedPhrase, lesson.language],
    );

    const moveSelection = useCallback(
        (direction: 1 | -1) => {
            setSelection((current) => {
                let s = current?.sentence ?? 0;
                let i = current
                    ? (direction === 1 ? current.end : current.start) + direction
                    : -1 + (direction === 1 ? 1 : 0);
                while (s >= 0 && s < tokenized.length) {
                    const tokens = tokenized[s].tokens;
                    while (i >= 0 && i < tokens.length) {
                        if (tokens[i].isWord) {
                            return { sentence: s, start: i, end: i };
                        }
                        i += direction;
                    }
                    s += direction;
                    i = direction === 1 ? 0 : (tokenized[s]?.tokens.length ?? 0) - 1;
                }

                return current;
            });
        },
        [tokenized],
    );

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if (
                event.target instanceof HTMLInputElement ||
                event.target instanceof HTMLTextAreaElement ||
                event.metaKey ||
                event.ctrlKey
            ) {
                return;
            }
            const keys: Record<string, () => void> = {
                ArrowRight: () => moveSelection(1),
                ArrowLeft: () => moveSelection(-1),
                Escape: () => setSelection(null),
            };
            if (selectedText) {
                keys['0'] = () => void forget(selectedText);
                keys['1'] = () => void update(selectedText, changeFor('learning', draft, selectedTerm));
                keys['2'] = () => void update(selectedText, changeFor('known', draft, selectedTerm));
                keys['k'] = keys['2'];
                keys['x'] = () => void update(selectedText, changeFor('ignored', draft, selectedTerm));
            }
            if (player) {
                keys[' '] = () => (player.isPlaying() ? player.pause() : player.play());
            }
            const action = keys[event.key];
            if (action) {
                event.preventDefault();
                action();
            }
        };
        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    }, [moveSelection, selectedText, selectedTerm, draft, update, forget, player]);

    const finish = async () => {
        const result = await save<{ known: number }>('POST', `/lessons/${lesson.id}/completion`, { words: newWords });
        setTerms((map) => {
            const copy = new Map(map);
            newWords.forEach((key) => copy.set(key, { id: 0, text: key, status: 'known', meaning: null, lemma: null }));

            return copy;
        });
        setCompleted(true);
        if (result !== undefined && next) {
            router.visit(`/lessons/${next.id}`);
        } else {
            router.reload({ only: ['terms'] });
        }
    };

    const panel = selectedText && (
        <WordPanel
            key={selectedText}
            text={selectedText}
            language={lesson.language}
            context={selected?.sentence.text ?? ''}
            term={selectedTerm}
            status={selectedStatus}
            draft={draft}
            onDraftChange={(next) => setEdit({ ...next, text: selectedText })}
            onChange={(change) => void update(selectedText, change)}
            onForget={() => void forget(selectedText)}
            phrase={selectedPhrase}
            onMine={(translation) => mine(selectedText, translation)}
            onExtend={
                selection && selected && selected.tokens.slice(selection.end + 1).some((token) => token.isWord)
                    ? () => {
                          const nextWord = selected.tokens.findIndex((token, i) => i > selection.end && token.isWord);
                          setSelection({ ...selection, end: nextWord });
                      }
                    : undefined
            }
        />
    );

    return (
        <div
            className={cn(
                'mx-auto grid w-full max-w-6xl gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]',
                // Room to scroll the last lines above the drawer.
                drawerOpen && 'pb-[60svh]',
            )}
        >
            <div className="flex min-w-0 flex-col gap-6">
                {lesson.youtube_id && (
                    <div className="sticky top-16 z-[5] overflow-hidden rounded-xl bg-black shadow-sm">
                        <div ref={videoRef} className="aspect-video w-full [&_iframe]:size-full" />
                    </div>
                )}
                {hasAudio && (
                    <audio ref={audioRef} src={`/lessons/${lesson.id}/audio`} preload="metadata" className="hidden" />
                )}

                <div className="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm text-muted-foreground">
                    <span>{format(t.app.reader.uniqueWords, { count: number(uniqueWords.length) })}</span>
                    <span className="flex items-center gap-1.5">
                        <span className="size-2.5 rounded-sm bg-sky-500/40" />
                        {format(t.app.reader.newWords, { count: number(newWords.length) })}
                    </span>
                    <span className="flex min-w-40 flex-1 items-center gap-2">
                        <Progress value={knownShare} className="max-w-48" />
                        {knownShare}%
                    </span>
                </div>

                <article className={timed ? 'ps-7' : ''}>
                    <LessonText
                        sentences={tokenized}
                        terms={terms}
                        phrases={phrases}
                        joiner={joiner}
                        selection={selection}
                        activeSentence={sync.active}
                        timed={timed}
                        rtl={language.rtl}
                        lang={lesson.language}
                        onSelect={select}
                        onSeek={sync.playSentence}
                    />
                </article>

                {player !== null || hasAudio || lesson.youtube_id ? (
                    <MediaControls player={player} sync={sync} count={sentences.length} />
                ) : null}

                <InsetCard
                    title={completed ? t.app.reader.completed : t.app.reader.finishTitle}
                    description={
                        newWords.length > 0
                            ? format(t.app.reader.finishHint, { count: number(newWords.length) })
                            : t.app.reader.finishNoNew
                    }
                    footer={
                        previous || next ? (
                            <>
                                {previous ? (
                                    <Link
                                        href={`/lessons/${previous.id}`}
                                        className="flex items-center gap-1 hover:text-foreground"
                                    >
                                        <ChevronLeftIcon className="size-3.5" />
                                        {previous.title}
                                    </Link>
                                ) : (
                                    <span />
                                )}
                                {next && (
                                    <Link
                                        href={`/lessons/${next.id}`}
                                        className="flex items-center gap-1 hover:text-foreground"
                                    >
                                        {next.title}
                                        <ChevronRightIcon className="size-3.5" />
                                    </Link>
                                )}
                            </>
                        ) : undefined
                    }
                >
                    <Button onClick={() => void finish()} className="self-start">
                        <CheckCheckIcon />
                        {next ? t.app.reader.finishAndNext : t.app.reader.finish}
                    </Button>
                </InsetCard>
            </div>

            <aside className="hidden lg:block">
                <div className="sticky top-20 flex flex-col gap-4">
                    {panel || (
                        <InsetCard title={t.app.reader.howTitle} description={t.app.reader.howHint}>
                            <ul className="flex flex-col gap-2 text-sm">
                                <li className="flex items-center gap-2">
                                    <span className="rounded bg-sky-500/20 px-1.5">{t.app.status.new}</span>
                                    {t.app.reader.legendNew}
                                </li>
                                <li className="flex items-center gap-2">
                                    <span className="rounded bg-amber-400/35 px-1.5">{t.app.status.learning}</span>
                                    {t.app.reader.legendLearning}
                                </li>
                                <li className="flex items-center gap-2">
                                    <span className="px-1.5 underline decoration-amber-500/70 decoration-2 underline-offset-4">
                                        {t.app.reader.phrase}
                                    </span>
                                    {t.app.reader.legendPhrase}
                                </li>
                            </ul>
                        </InsetCard>
                    )}
                </div>
            </aside>

            {isMobile && (
                <Drawer
                    open={drawerOpen}
                    onOpenChange={(open) => !open && setSelection(null)}
                    modal={false}
                    showSwipeHandle
                >
                    <DrawerContent className="max-h-[60svh] md:mx-auto md:w-full md:max-w-xl">
                        <DrawerTitle className="sr-only">{selectedText}</DrawerTitle>
                        <div className="overflow-y-auto overscroll-contain p-2 pb-[max(0.5rem,env(safe-area-inset-bottom))]">
                            {panel}
                        </div>
                    </DrawerContent>
                </Drawer>
            )}
        </div>
    );
}
