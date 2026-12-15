import { usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { GoogleIcon } from '@/components/auth/google-icon';
import { buttonVariants } from '@/components/ui/button';
import { FieldSeparator } from '@/components/ui/field';
import { Spinner } from '@/components/ui/spinner';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';

/**
 * The "Continue with Google" button and an "or" separator, shown only when
 * the server has Google credentials.
 */
export function SocialButtons() {
    const { providers } = usePage().props.auth;
    const { t } = useI18n();
    const [pending, setPending] = useState(false);

    // Coming back with the browser's back button restores the page from cache, still spinning.
    useEffect(() => {
        const reset = (event: PageTransitionEvent) => event.persisted && setPending(false);
        window.addEventListener('pageshow', reset);

        return () => window.removeEventListener('pageshow', reset);
    }, []);

    if (!providers.google) {
        return null;
    }

    return (
        <>
            {/* A plain link: the OAuth redirect leaves the app with a full page load. */}
            <a
                href="/auth/google/redirect"
                aria-disabled={pending}
                onClick={(event) => (pending ? event.preventDefault() : setPending(true))}
                className={cn(
                    buttonVariants({ variant: 'outline', size: 'lg' }),
                    'w-full aria-disabled:pointer-events-none aria-disabled:opacity-70',
                )}
            >
                {pending ? <Spinner /> : <GoogleIcon className="size-4" />}
                {t.auth.continueWithGoogle}
            </a>
            <FieldSeparator>{t.auth.or}</FieldSeparator>
        </>
    );
}
