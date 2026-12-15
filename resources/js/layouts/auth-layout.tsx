import { Head, Link, usePage } from '@inertiajs/react';
import { LanguagesIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { LanguageSwitcher } from '@/components/language-switcher';
import { ThemeSwitcher } from '@/components/theme-switcher';
import { BackgroundBeams } from '@/components/ui/background-beams';
import { useI18n } from '@/lib/i18n';

interface AuthLayoutProps {
    title: string;
    description: ReactNode;
    children: ReactNode;
}

/**
 * Split-screen layout for the sign-in and sign-up pages: the form on the left,
 * and a dark panel with Aceternity UI's background beams on the right.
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
                        <Link href="/" className="flex items-center gap-2 font-medium">
                            <span className="flex size-7 items-center justify-center rounded-md bg-primary text-primary-foreground">
                                <LanguagesIcon className="size-4" />
                            </span>
                            {name}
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

                <div className="relative hidden overflow-hidden bg-neutral-950 lg:flex dark:border-l dark:border-border lg:flex-col lg:justify-end">
                    <BackgroundBeams />
                    <figure className="relative z-10 flex max-w-lg flex-col gap-4 p-10 text-neutral-200">
                        <blockquote className="text-2xl leading-snug font-medium tracking-tight text-balance">
                            {t.meta.tagline}
                        </blockquote>
                        <figcaption className="text-sm text-neutral-400">
                            {format(t.meta.description, { name })}
                        </figcaption>
                    </figure>
                </div>
            </div>
        </>
    );
}
