import type { TermStatus } from '@/types/inertia';

export interface Sentence {
    id: number;
    position: number;
    paragraph: number;
    text: string;
    start_ms: number | null;
    end_ms: number | null;
}

export interface TermView {
    id: number;
    text: string;
    status: TermStatus;
    meaning: string | null;
    lemma: string | null;
}

/** A word's status in the reader: new means the user hasn't marked it yet. */
export type WordStatus = TermStatus | 'new';

export interface Selection {
    sentence: number;
    /** Token indexes of the first and last selected word. */
    start: number;
    end: number;
}

export const statusClasses: Record<WordStatus, string> = {
    new: 'bg-sky-500/20 hover:bg-sky-500/30 dark:bg-sky-400/20',
    learning: 'bg-amber-400/35 hover:bg-amber-400/50 dark:bg-amber-300/25',
    known: 'hover:bg-muted',
    ignored: 'hover:bg-muted',
};
