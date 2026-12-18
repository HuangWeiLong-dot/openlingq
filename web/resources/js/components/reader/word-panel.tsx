import { CheckIcon, ExternalLinkIcon, PickaxeIcon, PlusIcon } from '@/components/icons';
import { useEffect, useState } from 'react';

import { SpeakButton } from '@/components/speak-button';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldLabel } from '@/components/ui/field';
import { InsetCard } from '@/components/ui/inset-card';
import { Input } from '@/components/ui/input';
import { Kbd } from '@/components/ui/kbd';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';
import { getJSON } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { stripStress } from '@/lib/tokenize';
import { cn } from '@/lib/utils';
import type { TermStatus } from '@/types/inertia';

import type { TermView, WordStatus } from './types';

interface Definition {
    part_of_speech: string;
    text: string;
}

interface Entry {
    definitions: Definition[];
    lemma: string;
    /** The root form's own definitions, for an inflected word. */
    lemma_definitions?: Definition[];
}

/** A change to a word. A meaning or lemma left undefined stays as it is; an empty one is cleared. */
export interface WordChange {
    status: TermStatus;
    meaning?: string;
    lemma?: string;
}

/** What is typed in the panel, which may not be saved yet. */
export interface WordDraft {
    meaning: string;
    lemma: string;
}

export function draftOf(term: TermView | undefined): WordDraft {
    return { meaning: term?.meaning ?? '', lemma: term?.lemma ?? '' };
}

/** The change that saves a status along with whatever the draft changed. */
export function changeFor(status: TermStatus, draft: WordDraft, term: TermView | undefined): WordChange {
    const saved = draftOf(term);
    const meaning = draft.meaning.trim();
    const lemma = draft.lemma.trim();

    return {
        status,
        meaning: meaning === saved.meaning ? undefined : meaning,
        lemma: lemma === saved.lemma ? undefined : lemma,
    };
}

interface WordPanelProps {
    text: string;
    language: string;
    context: string;
    term: TermView | undefined;
    status: WordStatus;
    draft: WordDraft;
    onDraftChange: (draft: WordDraft) => void;
    onChange: (change: WordChange) => void;
    onForget: () => void;
    onExtend?: () => void;
    /** The words of the sentence the selection covers, as written there. */
    phrase: string;
    /** Saves the sentence for review; resolves false when it couldn't. */
    onMine: (translation: string) => Promise<boolean>;
}

const statuses: { status: WordStatus; key: string }[] = [
    { status: 'new', key: '0' },
    { status: 'learning', key: '1' },
    { status: 'known', key: '2' },
    { status: 'ignored', key: 'x' },
];

function dictionaries(language: string, text: string) {
    // Dictionaries title their pages without stress marks and macrons.
    const q = encodeURIComponent(stripStress(text));
    const links = [
        { name: 'Wiktionary', href: `https://en.wiktionary.org/wiki/${q}` },
        { name: 'Google Translate', href: `https://translate.google.com/?sl=${language}&tl=en&text=${q}` },
    ];
    // DeepL has no Latin.
    if (language !== 'la') {
        links.push({ name: 'DeepL', href: `https://www.deepl.com/translator#${language}/en/${q}` });
    }
    if (language === 'ja') {
        links.unshift({ name: 'Jisho', href: `https://jisho.org/search/${q}` });
    }
    if (language === 'zh') {
        links.unshift({ name: 'MDBG', href: `https://www.mdbg.net/chinese/dictionary?wdqb=${q}` });
    }
    if (language === 'la') {
        links.unshift({ name: 'Logeion', href: `https://logeion.uchicago.edu/${q}` });
    }

    return links;
}

/** Everything about the selected word: its status, meaning, root form and definitions. */
export function WordPanel({
    text,
    language,
    context,
    term,
    status,
    draft,
    onDraftChange,
    onChange,
    onForget,
    onExtend,
    phrase,
    onMine,
}: WordPanelProps) {
    const { t } = useI18n();
    const { meaning, lemma } = draft;
    const [entry, setEntry] = useState<Entry | null>(null);
    const savedLemma = term?.lemma ?? '';

    useEffect(() => {
        let cancelled = false;
        setEntry(null);
        const root = savedLemma ? `&lemma=${encodeURIComponent(savedLemma)}` : '';
        getJSON<Entry>(`/lookup?language=${language}&word=${encodeURIComponent(text)}${root}`)
            .then((found) => !cancelled && setEntry(found))
            .catch(() => !cancelled && setEntry({ definitions: [], lemma: '' }));

        return () => {
            cancelled = true;
        };
    }, [language, text, savedLemma]);

    const saving = status === 'new' ? 'learning' : status;
    const choose = (next: WordStatus) => {
        if (next === 'new') {
            onForget();
        } else {
            onChange(changeFor(next, draft, term));
        }
    };
    const saveText = (next: WordDraft = draft) => {
        const change = changeFor(saving, next, term);
        if (change.meaning !== undefined || change.lemma !== undefined) {
            onChange(change);
        }
    };
    return (
        <InsetCard
            title={
                <span lang={language} className="flex items-center gap-2 text-xl wrap-anywhere">
                    {text}
                    <SpeakButton text={text} language={language} label={t.app.reader.listen} />
                </span>
            }
            description={term?.lemma ? `${t.app.reader.formOf} ${term.lemma}` : undefined}
            action={<Badge variant="outline">{t.app.status[status]}</Badge>}
            footer={
                <>
                    <span className="flex flex-wrap gap-x-3 gap-y-1">
                        {dictionaries(language, text).map((d) => (
                            <a
                                key={d.name}
                                href={d.href}
                                target="_blank"
                                rel="noreferrer"
                                className="inline-flex items-center gap-1 hover:text-foreground"
                            >
                                {d.name}
                                <ExternalLinkIcon className="size-3" />
                            </a>
                        ))}
                    </span>
                </>
            }
        >
            <div className="grid grid-cols-2 gap-1.5">
                {statuses.map(({ status: s, key }) => (
                    <Button
                        key={s}
                        size="sm"
                        variant={status === s ? 'default' : 'outline'}
                        onClick={() => choose(s)}
                        className="justify-between max-lg:h-9"
                    >
                        {t.app.status[s]}
                        <Kbd
                            className={cn(
                                'hidden md:inline-flex',
                                status === s && 'bg-primary-foreground/20 text-primary-foreground',
                            )}
                        >
                            {key}
                        </Kbd>
                    </Button>
                ))}
            </div>

            <Field>
                <FieldLabel htmlFor="meaning">{t.app.reader.meaning}</FieldLabel>
                <Textarea
                    id="meaning"
                    rows={2}
                    value={meaning}
                    placeholder={t.app.reader.meaningPlaceholder}
                    onChange={(e) => onDraftChange({ ...draft, meaning: e.target.value })}
                    onBlur={() => saveText()}
                    onKeyDown={(e) => {
                        e.stopPropagation();
                        if (e.key === 'Enter' && !e.shiftKey) {
                            e.preventDefault();
                            saveText();
                        }
                    }}
                />
            </Field>

            <Field>
                <FieldLabel htmlFor="lemma">{t.app.reader.rootForm}</FieldLabel>
                <Input
                    id="lemma"
                    lang={language}
                    value={lemma}
                    placeholder={entry?.lemma || t.app.reader.rootFormPlaceholder}
                    onChange={(e) => onDraftChange({ ...draft, lemma: e.target.value })}
                    onBlur={() => saveText()}
                    onKeyDown={(e) => {
                        e.stopPropagation();
                        if (e.key === 'Enter') {
                            saveText();
                        }
                    }}
                />
                {entry?.lemma && entry.lemma !== lemma && (
                    <FieldDescription>
                        <button
                            type="button"
                            className="text-link"
                            onClick={() => saveText({ ...draft, lemma: entry.lemma })}
                        >
                            {t.app.reader.useLemma.replace('{lemma}', entry.lemma)}
                        </button>
                    </FieldDescription>
                )}
            </Field>

            <div className="flex flex-col gap-2">
                <span className="text-xs font-medium text-muted-foreground">{t.app.reader.dictionary}</span>
                {entry === null ? (
                    <div className="flex flex-col gap-1.5">
                        <Skeleton className="h-4 w-4/5" />
                        <Skeleton className="h-4 w-3/5" />
                    </div>
                ) : entry.definitions.length === 0 ? (
                    <p className="text-muted-foreground">{t.app.reader.noDefinitions}</p>
                ) : (
                    <Definitions
                        definitions={entry.definitions}
                        onPick={(text) => saveText({ ...draft, meaning: text })}
                    />
                )}
            </div>

            {entry && (entry.lemma_definitions?.length ?? 0) > 0 && (
                <div className="flex flex-col gap-2">
                    <span className="text-xs font-medium text-muted-foreground">
                        {t.app.reader.rootDefinitions.replace('{lemma}', savedLemma || entry.lemma)}
                    </span>
                    <Definitions
                        definitions={entry.lemma_definitions ?? []}
                        onPick={(text) => saveText({ ...draft, meaning: text })}
                    />
                </div>
            )}

            {context && <MineSentence language={language} context={context} phrase={phrase} onMine={onMine} />}

            {onExtend && (
                <Button variant="ghost" size="sm" className="self-start" onClick={onExtend}>
                    <PlusIcon />
                    {t.app.reader.extend}
                </Button>
            )}
        </InsetCard>
    );
}

function Definitions({ definitions, onPick }: { definitions: Definition[]; onPick: (text: string) => void }) {
    return (
        <ol className="flex list-decimal flex-col gap-1 ps-5 lg:max-h-48 lg:overflow-y-auto">
            {definitions.slice(0, 8).map((d, i) => (
                <li key={i}>
                    <span className="text-xs text-muted-foreground italic">{d.part_of_speech}</span>{' '}
                    <button type="button" className="text-left hover:underline" onClick={() => onPick(d.text)}>
                        {d.text}
                    </button>
                </li>
            ))}
        </ol>
    );
}

/** Step one of sentence mining: save the line the phrase was read in. */
function MineSentence({
    language,
    context,
    phrase,
    onMine,
}: {
    language: string;
    context: string;
    phrase: string;
    onMine: (translation: string) => Promise<boolean>;
}) {
    const { t } = useI18n();
    const [open, setOpen] = useState(false);
    const [translation, setTranslation] = useState('');
    const [state, setState] = useState<'idle' | 'saving' | 'saved'>('idle');
    const at = phrase ? context.indexOf(phrase) : -1;

    const submit = async () => {
        setState('saving');
        setState((await onMine(translation)) ? 'saved' : 'idle');
    };

    return (
        <div className="flex flex-col gap-2 border-l-2 ps-3">
            <p lang={language} className="text-muted-foreground">
                {at < 0 ? (
                    context
                ) : (
                    <>
                        {context.slice(0, at)}
                        <span className="text-foreground underline decoration-amber-500 decoration-2 underline-offset-4">
                            {phrase}
                        </span>
                        {context.slice(at + phrase.length)}
                    </>
                )}
            </p>
            {state === 'saved' ? (
                <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
                    <CheckIcon className="size-3.5" />
                    {t.app.reader.mined}
                </span>
            ) : open ? (
                <form
                    className="flex flex-col gap-2"
                    onSubmit={(event) => {
                        event.preventDefault();
                        void submit();
                    }}
                >
                    <Input
                        autoFocus
                        value={translation}
                        onChange={(event) => setTranslation(event.target.value)}
                        placeholder={t.app.reader.translationPlaceholder}
                        aria-label={t.app.reader.translation}
                    />
                    <Button type="submit" size="sm" className="self-start" disabled={state === 'saving'}>
                        {t.app.reader.saveSentence}
                    </Button>
                </form>
            ) : (
                <Button
                    variant="outline"
                    size="sm"
                    className="self-start"
                    title={t.app.reader.mineHint}
                    onClick={() => setOpen(true)}
                >
                    <PickaxeIcon />
                    {t.app.reader.mine}
                </Button>
            )}
        </div>
    );
}
