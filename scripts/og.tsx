/** @jsxRuntime automatic @jsxImportSource react */
// Renders public/og.png and public/og.mp4 from the components in resources/js/components/og.
// Run with `npm run og`. The video needs ffmpeg on the PATH.

import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import { Resvg } from '@resvg/resvg-js';
import type { ReactNode } from 'react';
import satori from 'satori';

import { Grid } from '../resources/js/components/og/grid';
import { Reader, type ReaderWord, type WordStatus } from '../resources/js/components/og/reader';

const width = 1200;
const height = 630;

const font = (weight: 400 | 500 | 600 | 700) => ({
    name: 'Inter',
    weight,
    style: 'normal' as const,
    data: readFileSync(`node_modules/@fontsource/inter/files/inter-latin-${weight}-normal.woff`),
});
const fonts = [font(400), font(500), font(600), font(700)];

// The lucide "languages" icon, the same one AppLogo uses.
const mark = (
    <svg
        width="26"
        height="26"
        viewBox="0 0 24 24"
        fill="none"
        stroke="#0a0a0a"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
    >
        <path d="m5 8 6 6" />
        <path d="m4 14 6-6 2-3" />
        <path d="M2 5h12" />
        <path d="M7 2h1" />
        <path d="m22 22-5-10-5 10" />
        <path d="M14 18h6" />
    </svg>
);

const card = (
    <Grid
        title="Read what you love. Learn every word."
        description="The open source alternative to LingQ."
        brand="openlingq"
        mark={mark}
    />
);

async function png(element: ReactNode): Promise<Buffer> {
    const svg = await satori(element, { width, height, fonts });

    return new Resvg(svg, { fitTo: { mode: 'width', value: width } }).render().asPng();
}

// Each step of the video: which word changes to which status, and for how long it holds.
const sentence = 'Leer lo que te gusta es la mejor forma de aprender un idioma.'.split(' ');
const fresh = new Set(['Leer', 'gusta', 'mejor', 'forma', 'aprender', 'idioma.']);
const steps: [word: string, status: WordStatus][] = [...fresh].flatMap((word) => [
    [word, 'learning'],
    [word, 'known'],
]);

function* frames(): Generator<[ReactNode, seconds: number]> {
    const status = new Map<string, WordStatus>(sentence.map((word) => [word, fresh.has(word) ? 'new' : 'known']));
    let known = 1204;

    const reader = () => {
        const words: ReaderWord[] = sentence.map((text) => ({ text, status: status.get(text)! }));

        return <Reader label="Reading · Spanish" words={words} knownCount={known} brand="openlingq" mark={mark} />;
    };

    yield [reader(), 1.5];

    for (const [word, next] of steps) {
        status.set(word, next);
        if (next === 'known') known++;
        yield [reader(), 0.45];
    }

    yield [reader(), 1.2];
    yield [card, 3];
}

writeFileSync('public/og.png', await png(card));
console.log('wrote public/og.png');

const dir = mkdtempSync(join(tmpdir(), 'og-'));
try {
    const list: string[] = [];
    let index = 0;
    for (const [element, seconds] of frames()) {
        const file = join(dir, `${String(index++).padStart(3, '0')}.png`);
        writeFileSync(file, await png(element));
        list.push(`file '${file}'`, `duration ${seconds}`);
    }
    // The concat demuxer ignores the last duration unless the last file is listed again.
    list.push(list.at(-2)!);
    writeFileSync(join(dir, 'frames.txt'), list.join('\n'));

    execFileSync(
        'ffmpeg',
        [
            '-y',
            '-loglevel',
            'error',
            '-f',
            'concat',
            '-safe',
            '0',
            '-i',
            join(dir, 'frames.txt'),
            '-vf',
            'fps=30,format=yuv420p',
            '-c:v',
            'libx264',
            '-preset',
            'slow',
            '-crf',
            '23',
            '-movflags',
            '+faststart',
            'public/og.mp4',
        ],
        { stdio: 'inherit' },
    );
    console.log('wrote public/og.mp4');
} finally {
    rmSync(dir, { recursive: true, force: true });
}
