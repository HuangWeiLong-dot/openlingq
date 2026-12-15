import { usePage } from '@inertiajs/react';

import { BottomGradient } from '@/components/auth/bottom-gradient';
import { GoogleIcon } from '@/components/auth/google-icon';
import { buttonVariants } from '@/components/ui/button';
import { FieldSeparator } from '@/components/ui/field';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';

/**
 * The "Continue with Google" button and an "or" separator, shown only when
 * the server has Google credentials.
 */
export function SocialButtons() {
    const { providers } = usePage().props.auth;
    const { t } = useI18n();

    if (!providers.google) {
        return null;
    }

    return (
        <>
            {/* A plain link: the OAuth redirect leaves the app with a full page load. */}
            <a
                href="/auth/google/redirect"
                className={cn(buttonVariants({ variant: 'outline', size: 'lg' }), 'group/btn relative w-full')}
            >
                <GoogleIcon className="size-4" />
                {t.auth.continueWithGoogle}
                <BottomGradient />
            </a>
            <FieldSeparator>{t.auth.or}</FieldSeparator>
        </>
    );
}
