import type { ReactNode } from 'react';

import { BottomGradient } from '@/components/auth/bottom-gradient';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

/** The primary form button, in the style of Aceternity UI's signup form. */
export function SubmitButton({ processing, children }: { processing: boolean; children: ReactNode }) {
    return (
        <Button
            type="submit"
            size="lg"
            disabled={processing}
            className="group/btn relative w-full bg-linear-to-br from-neutral-950 to-neutral-700 text-white shadow-[0px_1px_0px_0px_#ffffff40_inset,0px_-1px_0px_0px_#ffffff40_inset] hover:opacity-95 dark:from-neutral-800 dark:to-neutral-900 dark:shadow-[0px_1px_0px_0px_#27272a_inset,0px_-1px_0px_0px_#27272a_inset]"
        >
            {processing && <Spinner />}
            {children}
            <BottomGradient />
        </Button>
    );
}
