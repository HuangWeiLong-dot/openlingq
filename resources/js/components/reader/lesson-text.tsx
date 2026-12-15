import { PlayIcon } from '@/components/icons';
import { memo, useMemo } from 'react';

import { cn } from '@/lib/utils';
import type { Token } from '@/lib/tokenize';

import { statusClasses, type Selection, type Sentence, type TermView, type WordStatus } from './types';

export interface TokenizedSentence {
    sentence: Sentence;
    tokens: Token[];
}

interface LessonTextProps {
    sentences: TokenizedSentence[];
    terms: Map<string, TermView>;
    phrases: TermView[];
    joiner: string;
    selection: Selection | null;
    activeSentence: number | null;
    timed: boolean;
    rtl: boolean;
    lang: string;
    onSelect: (selection: Selection, extend: boolean) => void;
    onSeek: (sentence: number) => void;
}

export function statusOf(terms: Map<string, TermView>, key: string): WordStatus {
    return terms.get(key)?.status ?? 'new';
}

/**
 * Finds the saved phrases in a sentence, returning for each word token the
 * phrase it belongs to.
 */
function phraseMatches(tokens: Token[], phrases: TermView[], joiner: string): Map<number, TermView> {
    const matches = new Map<number, TermView>();
    if (phrases.length === 0) {
        return matches;
    }

    const words = tokens.flatMap((token, index) => (token.isWord ? [{ index, key: token.key }] : []));
    for (let i = 0; i < words.length; i++) {
        let text = words[i].key;
        for (let j = i + 1; j < Math.min(words.length, i + 8); j++) {
            text += joiner + words[j].key;
            const phrase = phrases.find((p) => p.text === text);
            if (phrase) {
                for (let k = i; k <= j; k++) {
                    matches.set(words[k].index, phrase);
                }
            }
        }
    }

    return matches;
}

/** The lesson's sentences, with each word coloured by how well it's known. */
export const LessonText = memo(function LessonText({
    sentences,
    terms,
    phrases,
    joiner,
    selection,
    activeSentence,
    timed,
    rtl,
    lang,
    onSelect,
    onSeek,
}: LessonTextProps) {
    const paragraphs = useMemo(() => {
        const groups: TokenizedSentence[][] = [];
        sentences.forEach((item, index) => {
            const previous = sentences[index - 1];
            if (timed || !previous || previous.sentence.paragraph !== item.sentence.paragraph) {
                groups.push([]);
            }
            groups[groups.length - 1].push(item);
        });

        return groups;
    }, [sentences, timed]);

    let index = -1;

    return (
        <div
            lang={lang}
            dir={rtl ? 'rtl' : 'ltr'}
            className={cn('flex flex-col text-xl leading-[1.9] md:text-[1.4rem]', timed ? 'gap-1' : 'gap-6')}
        >
            {paragraphs.map((paragraph, p) => (
                <p key={p} className={cn(timed && 'group/sentence relative')}>
                    {paragraph.map((item) => {
                        index++;
                        const s = index;
                        const matches = phraseMatches(item.tokens, phrases, joiner);
                        const active = activeSentence === s;

                        return (
                            <span
                                key={item.sentence.id}
                                data-sentence={s}
                                className={cn(
                                    'rounded-md transition-colors',
                                    timed && '-mx-2 block px-2 py-1',
                                    active && 'bg-primary/[0.06] ring-1 ring-primary/15',
                                )}
                            >
                                {timed && (
                                    <button
                                        type="button"
                                        onClick={() => onSeek(s)}
                                        className="absolute top-2.5 -left-7 hidden size-5 items-center justify-center rounded-full text-muted-foreground group-hover/sentence:flex hover:bg-muted hover:text-foreground md:flex md:opacity-0 md:group-hover/sentence:opacity-100"
                                        aria-label="Play sentence"
                                    >
                                        <PlayIcon className="size-3" />
                                    </button>
                                )}
                                {item.tokens.map((token, t) => {
                                    if (!token.isWord) {
                                        return <span key={t}>{token.text}</span>;
                                    }
                                    const phrase = matches.get(t);
                                    const status = statusOf(terms, token.key);
                                    const selected =
                                        selection?.sentence === s && t >= selection.start && t <= selection.end;

                                    return (
                                        <span
                                            key={t}
                                            role="button"
                                            tabIndex={-1}
                                            data-word
                                            data-selected={selected || undefined}
                                            onClick={(event) =>
                                                onSelect({ sentence: s, start: t, end: t }, event.shiftKey)
                                            }
                                            className={cn(
                                                'cursor-pointer rounded-[5px] px-[1px] transition-colors select-none',
                                                statusClasses[status],
                                                phrase &&
                                                    'underline decoration-2 underline-offset-[6px] ' +
                                                        (phrase.status === 'known'
                                                            ? 'decoration-emerald-500/50'
                                                            : 'decoration-amber-500/70'),
                                                selected && 'bg-primary text-primary-foreground hover:bg-primary',
                                            )}
                                        >
                                            {token.text}
                                        </span>
                                    );
                                })}
                                {!timed && joiner}
                            </span>
                        );
                    })}
                </p>
            ))}
        </div>
    );
});
