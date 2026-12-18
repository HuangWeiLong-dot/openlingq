/**
 * Reading text aloud with the browser's own voices (speechSynthesis), the
 * same as the reader's listen button. Where there is no voice for a language
 * the guided player shows the text instead of playing it.
 */

/** Whether this browser can read text aloud at all. */
export function canSpeak(): boolean {
    return typeof window !== 'undefined' && 'speechSynthesis' in window;
}

/**
 * Whether there is a voice for the language. Some browsers load their voices
 * late and list none at first: then we trust that one will come.
 */
export function hasVoice(language: string): boolean {
    if (!canSpeak()) {
        return false;
    }
    const voices = speechSynthesis.getVoices();

    return voices.length === 0 || voices.some((voice) => voice.lang.toLowerCase().startsWith(language.toLowerCase()));
}

export function speak(text: string, language: string, slowly = false) {
    if (!canSpeak()) {
        return;
    }
    speechSynthesis.cancel();
    const utterance = new SpeechSynthesisUtterance(text);
    utterance.lang = language;
    utterance.rate = slowly ? 0.6 : 0.95;
    speechSynthesis.speak(utterance);
}
