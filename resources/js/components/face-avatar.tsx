import { Facehash } from 'facehash';

import { cn } from '@/lib/utils';

const FACE_COLORS = ['#f59e0b', '#ec4899', '#3b82f6', '#10b981', '#8b5cf6', '#f97316', '#06b6d4', '#ef4444'];

/** Deterministic face generated from a seed such as an email (facehash.dev): same seed, same face. */
export function FaceAvatar({
    name,
    size = 28,
    showInitial = true,
    className,
}: {
    name: string;
    size?: number;
    showInitial?: boolean;
    className?: string;
}) {
    return (
        <Facehash
            aria-hidden="true"
            name={name}
            size={size}
            colors={FACE_COLORS}
            intensity3d="subtle"
            showInitial={showInitial}
            className={cn('flex-none overflow-hidden rounded-full text-black/80', className)}
        />
    );
}
