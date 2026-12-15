import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { AppLogo } from '@/components/app-logo';
import { LanguageSwitcher } from '@/components/language-switcher';
import { ThemeSwitcher } from '@/components/theme-switcher';
import { ReaderPreview } from '@/components/reader-preview';
import { useI18n } from '@/lib/i18n';

interface AuthLayoutProps {
    title: string;
    description: ReactNode;
    children: ReactNode;
}

/**
 * Split-screen layout for the sign-in and sign-up pages: the form on the left,
 * and a live preview of the reader on the right.
 */
export default function AuthLayout({ title, description, children }: AuthLayoutProps) {
    const { name } = usePage().props;
    const { t, format } = useI18n();

    return (
        <>
            <Head title={title} />

            <div className="grid min-h-svh lg:grid-cols-2">
                <div className="flex flex-col gap-4 p-6 md:p-10">
                    <div className="flex items-center justify-between gap-4">
                        <Link href="/">
                            <AppLogo />
                        </Link>
                        <ThemeSwitcher />
                    </div>

                    <div className="flex flex-1 items-center justify-center">
                        <div className="flex w-full max-w-sm flex-col gap-6">
                            <div className="flex flex-col gap-1.5">
                                <h1 className="text-xl font-semibold tracking-tight">{title}</h1>
                                <p className="text-sm text-muted-foreground">{description}</p>
                            </div>

                            {children}
                        </div>
                    </div>

                    <footer>
                        <LanguageSwitcher />
                    </footer>
                </div>

                <div className="hidden flex-col items-center justify-center gap-8 border-l bg-muted/40 p-10 lg:flex">
                    <ReaderPreview />
                    <figure className="flex max-w-lg flex-col gap-2">
                        <blockquote className="text-xl leading-snug font-medium tracking-tight text-balance">
                            {t.meta.tagline}
                        </blockquote>
                        <figcaption className="text-sm text-muted-foreground">
                            {format(t.meta.description, { name })}
                        </figcaption>
                    </figure>
                </div>
            </div>
        </>
    );
}
