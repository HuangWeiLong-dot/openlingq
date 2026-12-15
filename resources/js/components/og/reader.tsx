import type { ReactNode } from 'react';

import { BrandMark } from '@/components/og/brand-mark';
import { GridLines } from '@/components/og/grid-lines';

export type WordStatus = 'new' | 'learning' | 'known';

export interface ReaderWord {
    text: string;
    status: WordStatus;
}

export interface ReaderProps {
    label: string;
    words: ReaderWord[];
    knownCount: number;
    brand: string;
    mark?: ReactNode;
}

const highlight: Record<WordStatus, string> = {
    new: 'rgba(59,130,246,0.35)',
    learning: 'rgba(234,179,8,0.35)',
    known: 'rgba(0,0,0,0)',
};

/** A reading frame in the style of the grid block, with LingQ-like word highlights. */
export const Reader = ({ label, words, knownCount, brand, mark }: ReaderProps) => (
    <div
        style={{
            backgroundColor: '#0a0a0a',
            color: '#ffffff',
            display: 'flex',
            height: '100%',
            position: 'relative',
            width: '100%',
        }}
    >
        <GridLines />

        <div
            style={{
                color: '#a8a29e',
                display: 'flex',
                fontSize: '26px',
                fontWeight: 500,
                left: '128px',
                position: 'absolute',
                top: '100px',
            }}
        >
            {label}
        </div>

        <div
            style={{
                alignContent: 'center',
                display: 'flex',
                flexWrap: 'wrap',
                fontSize: '54px',
                fontWeight: 600,
                gap: '10px 14px',
                left: '128px',
                letterSpacing: '-0.02em',
                lineHeight: 1.2,
                position: 'absolute',
                right: '128px',
                top: '170px',
            }}
        >
            {words.map((word, index) => (
                <span
                    key={index}
                    style={{
                        backgroundColor: highlight[word.status],
                        borderRadius: '10px',
                        padding: '2px 10px',
                    }}
                >
                    {word.text}
                </span>
            ))}
        </div>

        <div
            style={{
                bottom: '96px',
                display: 'flex',
                flexDirection: 'column',
                left: '128px',
                position: 'absolute',
            }}
        >
            <span style={{ color: '#a8a29e', fontSize: '24px', fontWeight: 500 }}>Known words</span>
            <span style={{ fontSize: '44px', fontWeight: 700 }}>{knownCount.toLocaleString('en-US')}</span>
        </div>

        <div
            style={{
                alignItems: 'center',
                bottom: '96px',
                display: 'flex',
                gap: '14px',
                position: 'absolute',
                right: '96px',
            }}
        >
            <BrandMark background="#ffffff" radius={12} size={48}>
                {mark}
            </BrandMark>
            <span style={{ fontSize: '30px', fontWeight: 600 }}>{brand}</span>
        </div>
    </div>
);
