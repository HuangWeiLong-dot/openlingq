import '@inertiajs/core';

import type { Locale } from '@/lib/i18n/config';

export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    provider: 'google' | null;
    created_at: string;
    updated_at: string;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        flashDataType: {
            error?: string;
        };
        sharedPageProps: {
            name: string;
            locale: Locale;
            status?: string | null;
            auth: {
                user: User | null;
                providers: { google: boolean };
            };
        };
    }
}
