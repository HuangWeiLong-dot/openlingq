import { useEffect, useRef } from 'react';

import { cn } from '@/lib/utils';

type Rgb = [number, number, number];

/** Yellow-400, the brand accent. */
const YELLOW: Rgb = [250, 204, 21];

// 4×4 ordered (Bayer) matrix, normalized to 0–1 thresholds.
const BAYER4 = [
    [0, 8, 2, 10],
    [12, 4, 14, 6],
    [3, 11, 1, 9],
    [15, 7, 13, 5],
].map((row) => row.map((value) => (value + 0.5) / 16));

const MAX_COLS = 960;
const MAX_ROWS = 600;

/**
 * An ordered-dither wash that dissolves downwards into the background, from
 * podcastlookup.com's dither kit. Painted once per size change on a low-res
 * canvas, so it costs nothing as a page background.
 */
export function DitherGradient({
    color = YELLOW,
    cell = 4,
    opacity = 1,
    className,
}: {
    color?: Rgb;
    cell?: number;
    opacity?: number;
    className?: string;
}) {
    const wrapRef = useRef<HTMLDivElement>(null);
    const canvasRef = useRef<HTMLCanvasElement>(null);

    useEffect(() => {
        const wrap = wrapRef.current;
        const canvas = canvasRef.current;
        const context = canvas?.getContext('2d');
        if (!wrap || !canvas || !context) {
            return;
        }
        const [r, g, b] = color;
        const paint = () => {
            const box = wrap.getBoundingClientRect();
            const cols = Math.min(MAX_COLS, Math.max(4, Math.round(box.width / cell)));
            const rows = Math.min(MAX_ROWS, Math.max(4, Math.round(box.height / cell)));
            canvas.width = cols;
            canvas.height = rows;
            for (let y = 0; y < rows; y++) {
                const density = 1 - (y + 0.5) / rows;
                for (let x = 0; x < cols; x++) {
                    const lit = density > (BAYER4[y & 3]?.[x & 3] ?? 1);
                    const alpha = (lit ? 0.35 + 0.65 * density : 0.12 * density) * opacity;
                    if (alpha > 0.004) {
                        context.fillStyle = `rgba(${r},${g},${b},${alpha})`;
                        context.fillRect(x, y, 1, 1);
                    }
                }
            }
        };
        paint();
        const observer = new ResizeObserver(paint);
        observer.observe(wrap);
        return () => observer.disconnect();
    }, [color, cell, opacity]);

    return (
        <div
            ref={wrapRef}
            aria-hidden="true"
            className={cn('pointer-events-none absolute inset-0 overflow-hidden', className)}
        >
            <canvas
                ref={canvasRef}
                className="absolute inset-0 h-full w-full"
                style={{ imageRendering: 'pixelated' }}
            />
        </div>
    );
}
