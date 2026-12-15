import '@inertiajs/core';

import type { Locale } from '@/lib/i18n/config';

export interface Language {
    code: string;
    name: string;
    spaceless: boolean;
    rtl: boolean;
}

export type TermStatus = 'learning' | 'known' | 'ignored';

export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    provider: 'google' | null;
    study_language: string | null;
    created_at: string;
    updated_at: string;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        flashDataType: {
            error?: string;
            token?: string;
            subscribed?: boolean;
        };
        sharedPageProps: {
            name: string;
            locale: Locale;
            languages: Language[];
            reviews: { due: number };
            billing: { enabled: boolean; paid: boolean };
            status?: string | null;
            auth: {
                user: User | null;
                providers: { google: boolean };
            };
        };
    }
}
