/**
 * Desert Ant Labs' on-device models (desertant.com), loaded only when a page
 * needs one: Tongue tells which language a text is in, Voz transcribes speech
 * with a time on every word. Both run in the browser; nothing leaves the device.
 */
import tongueMetaUrl from '@desert-ant-labs/tongue/model/tongue_meta.json?url';
import tongueWeightsUrl from '@desert-ant-labs/tongue/model/tongue_int8.bin?url';

/** The languages Voz transcribes (it doesn't detect which one is spoken). */
export const vozLanguages = [
    'bg',
    'cs',
    'da',
    'de',
    'el',
    'en',
    'es',
    'et',
    'fi',
    'fr',
    'hr',
    'hu',
    'it',
    'lt',
    'lv',
    'mt',
    'nl',
    'pl',
    'pt',
    'ro',
    'ru',
    'sk',
    'sl',
    'sv',
    'uk',
];

export interface DesertantSettings {
    enabled: boolean;
    api_key: string;
}

let configured = false;

async function configure(settings: DesertantSettings) {
    if (configured || !settings.api_key) {
        return;
    }
    const { DesertAnt } = await import('@desert-ant-labs/tongue');
    DesertAnt.configure({ apiKey: settings.api_key });
    configured = true;
}

type Tongue = Awaited<ReturnType<(typeof import('@desert-ant-labs/tongue'))['Tongue']['load']>>;
let tongue: Promise<Tongue> | null = null;

/** Tongue, loaded once: a 2 MB model that detects a text's language in microseconds. */
export function loadTongue(settings: DesertantSettings): Promise<Tongue> {
    tongue ??= (async () => {
        await configure(settings);
        const { Tongue } = await import('@desert-ant-labs/tongue');
        const [meta, weights] = await Promise.all([
            fetch(tongueMetaUrl).then((r) => r.text()),
            fetch(tongueWeightsUrl).then((r) => r.arrayBuffer()),
        ]);

        return Tongue.fromBytes(meta, new Uint8Array(weights));
    })();
    tongue.catch(() => (tongue = null));

    return tongue;
}

type Voz = Awaited<ReturnType<(typeof import('@desert-ant-labs/voz'))['Voz']['load']>>;
let voz: Promise<Voz> | null = null;

/** Voz, loaded once. The first load downloads the model (about 400 MB), which the browser then keeps. */
export function loadVoz(settings: DesertantSettings, onProgress?: (fraction: number) => void): Promise<Voz> {
    voz ??= (async () => {
        await configure(settings);
        const { Voz } = await import('@desert-ant-labs/voz');

        // Where vite.config.ts copies the worker and its cores.
        return Voz.load({ onProgress, assetsUrl: '/build/ant-web/' });
    })();
    voz.catch(() => (voz = null));

    return voz;
}

/** Whether this browser can run Voz: WebAssembly SIMD and module workers. */
export function canRunVoz(): boolean {
    if (typeof WebAssembly === 'undefined' || typeof Worker === 'undefined') {
        return false;
    }
    // The smallest module that uses a SIMD instruction.
    const simd = new Uint8Array([
        0, 97, 115, 109, 1, 0, 0, 0, 1, 5, 1, 96, 0, 1, 123, 3, 2, 1, 0, 10, 10, 1, 8, 0, 65, 0, 253, 15, 253, 98, 11,
    ]);

    return WebAssembly.validate(simd);
}
