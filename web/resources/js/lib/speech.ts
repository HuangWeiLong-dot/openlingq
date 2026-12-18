/**
 * Reading text aloud. Gradium's Phonon speaks on the device for the languages
 * the server offers a checkpoint for (the `speech` page prop), loaded the
 * first time a page speaks in that language; the browser's own voices
 * (speechSynthesis) speak the others, and wherever Phonon can't run. Where
 * neither can, callers show the meaning instead.
 *
 * The page isn't cross-origin isolated (that would break YouTube embeds and
 * images from other sites after an Inertia visit), so Phonon runs on one CPU
 * thread, or on the GPU where the browser offers WebGPU.
 */
import { usePage } from '@inertiajs/react';
import type { Lang, PhononTTS, SpeechStats } from 'phonon-tts';
import { useCallback, useEffect, useSyncExternalStore } from 'react';

/** A language the server offers a Phonon checkpoint for, and its files. */
export interface PhononLanguage {
    language: string;
    model: string;
    revision: string;
    license: string;
    sample_rate: number;
    /** `coreml` is a Core ML bundle, for iOS; the web uses the other files. */
    files: { config: string; tokenizer: string; weights_q8: string; coreml?: string };
    voice: { name: string; url: string };
}

export interface SpeechSettings {
    phonon: PhononLanguage[];
}

/** A language's Phonon voice: not loaded, downloading the first time, starting from the cache, ready, or unable to run here. */
export type VoiceState =
    | { step: 'idle' }
    | { step: 'downloading'; progress: number | null }
    | { step: 'starting' }
    | { step: 'ready' }
    | { step: 'failed' };

const idle: VoiceState = { step: 'idle' };
const states = new Map<string, VoiceState>();
const listeners = new Set<() => void>();

function setState(language: string, state: VoiceState) {
    states.set(language, state);
    listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void) {
    listeners.add(listener);

    return () => listeners.delete(listener);
}

function phononFor(settings: SpeechSettings | undefined, language: string): PhononLanguage | undefined {
    if (states.get(language)?.step === 'failed' || !canRunPhonon()) {
        return undefined;
    }

    return settings?.phonon.find((entry) => entry.language === language);
}

/** Whether this browser can run Phonon: WebAssembly SIMD, module workers and Web Audio. */
export function canRunPhonon(): boolean {
    if (typeof WebAssembly === 'undefined' || typeof Worker === 'undefined' || typeof AudioContext === 'undefined') {
        return false;
    }
    // The smallest module that uses a SIMD instruction.
    const simd = new Uint8Array([
        0, 97, 115, 109, 1, 0, 0, 0, 1, 5, 1, 96, 0, 1, 123, 3, 2, 1, 0, 10, 10, 1, 8, 0, 65, 0, 253, 15, 253, 98, 11,
    ]);

    return WebAssembly.validate(simd);
}

/**
 * Whether the browser has a voice for the language. Some browsers load their
 * voices late and list none at first: then we trust that one will come.
 */
export function hasBrowserVoice(language: string): boolean {
    if (typeof window === 'undefined' || !('speechSynthesis' in window)) {
        return false;
    }
    const voices = speechSynthesis.getVoices();

    return voices.length === 0 || voices.some((voice) => voice.lang.toLowerCase().startsWith(language.toLowerCase()));
}

/** Whether the language can be spoken here at all, with Phonon or a browser voice. */
export function canSpeak(settings: SpeechSettings | undefined, language: string): boolean {
    return phononFor(settings, language) !== undefined || hasBrowserVoice(language);
}

const models = new Map<string, Promise<PhononTTS>>();

/** The language's Phonon model, loaded once a page; the package keeps its files in the Cache API. */
function loadPhonon(entry: PhononLanguage): Promise<PhononTTS> {
    const loaded = models.get(entry.language);
    if (loaded) {
        return loaded;
    }

    const language = entry.language;
    const model = (async () => {
        setState(language, { step: 'starting' });
        const { PhononTTS } = await import('phonon-tts');
        const files = new Map<string, { loaded: number; total: number | null }>();
        const tts = await PhononTTS.load({
            lang: language as Lang,
            model: {
                weights: { q8: entry.files.weights_q8 },
                tokenizer: entry.files.tokenizer,
                config: entry.files.config,
                voices: { [entry.voice.name]: entry.voice.url },
                defaultVoice: entry.voice.name,
            },
            voices: [entry.voice.name],
            device: 'auto',
            onProgress: ({ file, loaded, total, cached }) => {
                if (cached) {
                    return;
                }
                files.set(file, { loaded, total });
                const all = [...files.values()];
                const done = all.reduce((n, f) => n + f.loaded, 0);
                const size = all.reduce((n, f) => n + (f.total ?? 0), 0);
                const known = all.every((f) => f.total !== null) && size > 0;
                setState(language, { step: 'downloading', progress: known ? done / size : null });
            },
        });
        console.info(
            `[speech] Phonon ${entry.model} (${language}, voice ${entry.voice.name}) runs on ${tts.device} ` +
                `(${tts.deviceReason}), ${tts.threads} thread(s) (${tts.threadsReason}).`,
        );
        setState(language, { step: 'ready' });

        return tts;
    })();
    model.catch((error: unknown) => {
        // For the rest of the visit the browser's voices speak this language.
        console.warn(`[speech] Phonon couldn't start for ${language}; the browser's voices take over.`, error);
        setState(language, { step: 'failed' });
    });
    models.set(language, model);

    return model;
}

/** Whether the language's model is already in the browser's cache, so loading it downloads nothing. */
async function isCached(entry: PhononLanguage): Promise<boolean> {
    if (typeof caches === 'undefined') {
        return false;
    }
    try {
        const cache = await caches.open('phonon-tts-v1');

        return (await cache.match(new URL(entry.files.weights_q8, location.href).href)) !== undefined;
    } catch {
        return false;
    }
}

let context: AudioContext | null = null;

/** One audio context for the page, made on the reader's first key or click, as browsers ask. */
function audioContext(): AudioContext {
    context ??= new AudioContext();
    if (context.state === 'suspended') {
        void context.resume();
    }

    return context;
}

let unlocking = false;
function unlockAudioOnFirstGesture() {
    if (unlocking) {
        return;
    }
    unlocking = true;
    const unlock = () => {
        audioContext();
        document.removeEventListener('pointerdown', unlock, true);
        document.removeEventListener('keydown', unlock, true);
    };
    document.addEventListener('pointerdown', unlock, true);
    document.addEventListener('keydown', unlock, true);
}

/** The last sentences spoken, so hearing one again, or slowly, needs no new generation. */
const spoken = new Map<string, Float32Array>();
function remember(key: string, pcm: Float32Array) {
    spoken.delete(key);
    spoken.set(key, pcm);
    const oldest = spoken.keys().next().value;
    if (spoken.size > 40 && oldest !== undefined) {
        spoken.delete(oldest);
    }
}

interface Playback {
    stopped: boolean;
    stop: () => void;
}

let current: Playback | null = null;

/** Stop whatever is being said, by Phonon or the browser. */
export function stopSpeaking() {
    if (current) {
        current.stopped = true;
        current.stop();
        current = null;
    }
    if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
        speechSynthesis.cancel();
    }
}

/**
 * Say the text in the language: with Phonon when the server offers it and it
 * runs here, else with a browser voice. Resolves to false when nothing could
 * say it. The next call, or stopSpeaking, cuts it off.
 */
export async function speak(
    settings: SpeechSettings | undefined,
    text: string,
    language: string,
    slowly = false,
): Promise<boolean> {
    stopSpeaking();
    const entry = phononFor(settings, language);
    if (entry) {
        const playback: Playback = { stopped: false, stop: () => {} };
        current = playback;
        try {
            await speakWithPhonon(entry, text, slowly, playback);

            return true;
        } catch (error) {
            if (playback.stopped) {
                return true;
            }
            console.warn(`[speech] Phonon couldn't say this; the browser's voice says it instead.`, error);
        }
    }

    return speakWithBrowser(text, language, slowly);
}

async function speakWithPhonon(entry: PhononLanguage, text: string, slowly: boolean, playback: Playback) {
    const tts = await loadPhonon(entry);
    if (playback.stopped) {
        return;
    }
    const key = `${entry.language}\n${text}`;
    const known = spoken.get(key);

    if (slowly) {
        const pcm = known ?? (await generate(tts, entry, text, playback));
        if (pcm && !playback.stopped) {
            remember(key, pcm);
            await playSlowly(pcm, tts.sampleRate, playback);
        }
        return;
    }

    // Each chunk plays as soon as it is generated, right after the one before.
    const ctx = audioContext();
    const output = ctx.createGain();
    output.connect(ctx.destination);
    const sources: AudioBufferSourceNode[] = [];
    let at = 0;
    const play = (pcm: Float32Array) => {
        const buffer = ctx.createBuffer(1, pcm.length, tts.sampleRate);
        buffer.getChannelData(0).set(pcm);
        const source = ctx.createBufferSource();
        source.buffer = buffer;
        source.connect(output);
        at = Math.max(at, ctx.currentTime + 0.02);
        source.start(at);
        at += buffer.duration;
        sources.push(source);
    };
    playback.stop = () => {
        sources.forEach((source) => source.stop());
        output.disconnect();
    };

    if (known) {
        play(known);
        return;
    }
    const pcm = await generate(tts, entry, text, playback, play);
    if (pcm) {
        remember(key, pcm);
    }
}

/** The text's audio, each chunk handed to play as it is generated; null when stopped. */
async function generate(
    tts: PhononTTS,
    entry: PhononLanguage,
    text: string,
    playback: Playback,
    play?: (pcm: Float32Array) => void,
): Promise<Float32Array | null> {
    const controller = new AbortController();
    const stopPlaying = playback.stop;
    playback.stop = () => {
        controller.abort();
        stopPlaying();
    };
    const stream = tts.stream(text, { signal: controller.signal });
    const chunks: Float32Array[] = [];
    for await (const pcm of stream) {
        if (playback.stopped) {
            break;
        }
        chunks.push(pcm);
        play?.(pcm);
    }
    const stats = await stream.done;
    report(entry, tts, stats);
    if (stats.cancelled || playback.stopped) {
        return null;
    }
    const { concatPcm } = await import('phonon-tts');

    return concatPcm(chunks);
}

/** The stream's numbers, in the console, for whoever checks speech on a device. */
function report(entry: PhononLanguage, tts: PhononTTS, stats: SpeechStats) {
    const seconds = (stats.samples ?? 0) / tts.sampleRate;
    const numbers = {
        chunks: stats.chunks,
        frames: stats.frames,
        samples: stats.samples,
        audioSeconds: Number(seconds.toFixed(2)),
        firstAudioMs: stats.firstAudioMs,
        totalMs: stats.totalMs,
        stepMs: stats.stepMs?.avg,
        realTimeFactor: stats.totalMs && seconds ? Number((stats.totalMs / 1000 / seconds).toFixed(2)) : null,
        cancelled: stats.cancelled,
    };
    console.info(`[speech] Phonon ${entry.language} (${tts.device}) stream: ${JSON.stringify(numbers)}`);
}

/** Slowly, keeping the pitch: an audio element stretches time, which Web Audio can't. */
async function playSlowly(pcm: Float32Array, sampleRate: number, playback: Playback) {
    const { encodeWav } = await import('phonon-tts');
    const url = URL.createObjectURL(encodeWav(pcm, sampleRate));
    const audio = new Audio(url);
    audio.preservesPitch = true;
    audio.playbackRate = 0.7;
    playback.stop = () => audio.pause();
    audio.addEventListener('ended', () => URL.revokeObjectURL(url), { once: true });
    await audio.play();
}

function speakWithBrowser(text: string, language: string, slowly: boolean): boolean {
    if (!hasBrowserVoice(language)) {
        return false;
    }
    const utterance = new SpeechSynthesisUtterance(text);
    utterance.lang = language;
    utterance.rate = slowly ? 0.6 : 0.95;
    speechSynthesis.speak(utterance);

    return true;
}

/**
 * Speech in one language, for a component: whether it can speak, how its
 * Phonon voice is getting ready, and functions to speak and stop. With warm,
 * a model already in the browser's cache starts at once, so the first
 * sentence plays without a wait; nothing is downloaded before a page speaks.
 */
export function useSpeech(language: string, { warm = false } = {}) {
    const { speech } = usePage().props;
    const state = useSyncExternalStore(
        subscribe,
        () => states.get(language) ?? idle,
        () => idle,
    );
    const entry = phononFor(speech, language);

    useEffect(unlockAudioOnFirstGesture, []);
    useEffect(() => {
        if (warm && entry) {
            void isCached(entry).then((cached) => {
                if (cached) {
                    loadPhonon(entry).catch(() => {});
                }
            });
        }
    }, [warm, entry]);

    const say = useCallback(
        (text: string, slowly = false) => speak(speech, text, language, slowly),
        [speech, language],
    );

    return {
        available: canSpeak(speech, language),
        phonon: entry !== undefined,
        state,
        speak: say,
        stop: stopSpeaking,
    };
}
