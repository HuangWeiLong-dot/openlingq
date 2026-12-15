/**
 * Splits text into words and the spaces and punctuation between them, with
 * the browser's dictionary-based segmenter, so Japanese, Chinese and Thai,
 * which don't put spaces between words, split into real words.
 */

export interface Token {
    text: string;
    /** The lowercased form words are saved under; empty for non-words. */
    key: string;
    isWord: boolean;
}

const segmenters = new Map<string, Intl.Segmenter>();

function segmenter(language: string): Intl.Segmenter {
    let s = segmenters.get(language);
    if (!s) {
        s = new Intl.Segmenter(language, { granularity: 'word' });
        segmenters.set(language, s);
    }

    return s;
}

export function normalize(text: string): string {
    return text
        .replace(/^[\p{P}\p{S}\s]+|[\p{P}\p{S}\s]+$/gu, '')
        .replace(/\s+/g, ' ')
        .toLowerCase();
}

export function tokenize(text: string, language: string): Token[] {
    const tokens: Token[] = [];
    for (const part of segmenter(language).segment(text)) {
        const isWord = part.isWordLike === true && /\p{L}|\p{N}/u.test(part.segment);
        tokens.push({ text: part.segment, key: isWord ? normalize(part.segment) : '', isWord });
    }

    return tokens;
}
