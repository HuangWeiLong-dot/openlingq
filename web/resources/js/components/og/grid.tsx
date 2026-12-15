import type { ReactNode } from 'react';

import { BrandMark } from '@/components/og/brand-mark';
import { GridLines } from '@/components/og/grid-lines';

export interface GridProps {
    title: string;
    description: string;
    brand: string;
    logo?: string;
    /** Rendered inside the brand tile when there is no `logo`, such as an inline SVG icon. */
    mark?: ReactNode;
}

export const Grid = ({ title, description, brand, logo = '', mark }: GridProps) => (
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
                bottom: '128px',
                display: 'flex',
                flexDirection: 'column',
                justifyContent: 'center',
                left: '128px',
                position: 'absolute',
                right: '128px',
                top: '128px',
                width: '896px',
            }}
        >
            <div
                style={{
                    display: 'flex',
                    flexGrow: 1,
                    fontSize: title && title.length > 20 ? 64 : 80,
                    fontWeight: 600,
                    letterSpacing: '-0.04em',
                    lineHeight: 1.1,
                    textWrap: 'balance',
                }}
            >
                {title}
            </div>
            <div
                style={{
                    color: '#a8a29e',
                    display: 'flex',
                    flexGrow: 1,
                    fontSize: '40px',
                    fontWeight: 500,
                    lineHeight: 1.5,
                    marginTop: '24px',
                    textWrap: 'balance',
                }}
            >
                {description}
            </div>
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
            <BrandMark background="#ffffff" radius={12} size={48} src={logo}>
                {mark}
            </BrandMark>
            <span
                style={{
                    fontSize: '30px',
                    fontWeight: 600,
                }}
            >
                {brand}
            </span>
        </div>
    </div>
);
