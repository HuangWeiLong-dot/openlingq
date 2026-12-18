import '@inertiajs/core';

import type { Locale } from '@/lib/i18n/config';
import type { SpeechSettings } from '@/lib/speech';

export interface Language {
    code: string;
    name: string;
    spaceless: boolean;
    rtl: boolean;
}

/** A Stripe price: amount in the currency's smallest unit, such as cents. */
export interface Price {
    amount: number;
    currency: string;
}

export type TermStatus = 'learning' | 'known' | 'ignored';

export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    provider: 'google' | null;
    /** The Discord account linked in Settings. */
    discord_username: string | null;
    is_admin: boolean;
    study_language: string | null;
    created_at: string;
    updated_at: string;
}

export type OnboardingStepKey = 'language' | 'import' | 'lookup' | 'known' | 'review' | 'assistant';

export interface OnboardingStep {
    key: OnboardingStepKey;
    href: string;
    done: boolean;
}

/** The setup guide, worked out on the server from what the reader has done. */
export interface Onboarding {
    steps: OnboardingStep[];
    extras: OnboardingStep[];
    done: number;
    total: number;
    complete: boolean;
    known: number;
    lessons: number;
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
            /** Whether people can link a Discord account in Settings. */
            discord: { enabled: boolean };
            /** Desert Ant Labs' on-device models: whether to run them, and their key. */
            desertant: { enabled: boolean; api_key: string };
            /** The languages pages speak with Gradium's Phonon on the device, and where its files are. */
            speech: SpeechSettings;
            billing: {
                enabled: boolean;
                paid: boolean;
                /** From Stripe; missing without billing or when Stripe can't be reached. */
                prices?: Record<'monthly' | 'annually', Price>;
            };
            /** On public pages: their language prefix ("" or "/fr") and their address in each language. */
            seo?: { prefix: string; alternates: Record<Locale, string> };
            /** Missing for guests and once the reader has put the guide away. */
            onboarding?: Onboarding;
            status?: string | null;
            auth: {
                user: User | null;
                providers: { google: boolean };
                /** False when the install takes no new accounts. */
                registration: boolean;
            };
        };
    }
}
