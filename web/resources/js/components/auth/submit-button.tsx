import type { ReactNode } from 'react';

import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

/** The primary form button of the sign-in and sign-up pages. */
export function SubmitButton({ processing, children }: { processing: boolean; children: ReactNode }) {
    return (
        <Button type="submit" size="lg" disabled={processing} className="w-full">
            {processing && <Spinner />}
            {children}
        </Button>
    );
}
