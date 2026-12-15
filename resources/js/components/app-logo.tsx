import { usePage } from '@inertiajs/react';

import { cn } from '@/lib/utils';

export function AppLogo({ className }: { className?: string }) {
    const { name } = usePage().props;

    return <span className={cn('font-semibold tracking-tight', className)}>{name}</span>;
}
