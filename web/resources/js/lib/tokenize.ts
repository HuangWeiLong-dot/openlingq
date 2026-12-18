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

/**
 * The key a word is saved under. Marks written only for learners don't count:
 * stress marks over Cyrillic vowels (молоко́ is молоко) and Latin macrons (rosā is rosa).
 */
export function normalize(text: string): string {
    return stripStress(text)
        .replace(/^[\p{P}\p{S}\s]+|[\p{P}\p{S}\s]+$/gu, '')
        .replace(/\s+/g, ' ')
        .toLowerCase();
}

export function stripStress(text: string): string {
    if (!/[\u0300\u0301\u0304ѐѝāēīōūȳĀĒĪŌŪȲ]/u.test(text)) {
        return text;
    }

    return text
        .normalize('NFD')
        .replace(/(\p{Script=Cyrillic})[\u0300\u0301]/gu, '$1')
        .replace(/([aeiouyAEIOUY])\u0304/gu, '$1')
        .normalize('NFC');
}

export function tokenize(text: string, language: string): Token[] {
    const tokens: Token[] = [];
    for (const part of segmenter(language).segment(text)) {
        const isWord = part.isWordLike === true && /\p{L}|\p{N}/u.test(part.segment);
        tokens.push({ text: part.segment, key: isWord ? normalize(part.segment) : '', isWord });
    }

    return tokens;
}
