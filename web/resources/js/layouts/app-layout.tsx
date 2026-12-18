import { Head, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';
import { CloudOffIcon } from '@/components/icons';

import { AppSidebar } from '@/components/app-sidebar';
import { OnboardingBuddy } from '@/components/onboarding-buddy';
import { Separator } from '@/components/ui/separator';
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar';
import { flushQueue, setQueueUser } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';

interface AppLayoutProps {
    title: string;
    /** Shown before the title in the header, like the book a chapter is from. */
    parent?: ReactNode;
    actions?: ReactNode;
    children: ReactNode;
    className?: string;
}

/** The signed-in app: shadcn's inset sidebar, with the page in the inset. */
export default function AppLayout({ title, parent, actions, children, className }: AppLayoutProps) {
    const { t } = useI18n();
    const page = usePage();
    // Set while rendering, so it's known before any page saves or flushes.
    setQueueUser(page.props.auth.user?.id ?? null);
    const online = useOnline();
    const { toast } = page.flash as { toast?: unknown };

    return (
        <SidebarProvider>
            <Head title={title} />
            <AppSidebar />
            <SidebarInset>
                <header className="sticky top-0 z-10 flex h-14 shrink-0 items-center gap-2 rounded-t-xl border-b bg-background/90 px-4 backdrop-blur">
                    <SidebarTrigger className="-ml-1 max-md:size-9" />
                    <Separator orientation="vertical" className="mr-1 data-vertical:h-4 data-vertical:self-auto" />
                    <div className="flex min-w-0 flex-1 items-center gap-1.5 text-sm">
                        {parent && (
                            <>
                                <span className="hidden truncate text-muted-foreground md:inline">{parent}</span>
                                <span className="hidden text-muted-foreground md:inline">/</span>
                            </>
                        )}
                        <h1 className="truncate font-medium">{title}</h1>
                    </div>
                    {!online && (
                        <span className="flex items-center gap-1.5 rounded-full bg-muted px-2.5 py-1 text-xs text-muted-foreground">
                            <CloudOffIcon className="size-3.5" />
                            {t.app.offline}
                        </span>
                    )}
                    {actions && <div className="flex items-center gap-2">{actions}</div>}
                </header>
                {typeof toast === 'string' && (
                    <div role="status" className="mx-4 mt-4 rounded-lg border bg-muted/50 px-4 py-2 text-sm">
                        {toast}
                    </div>
                )}
                <div className={cn('flex flex-1 flex-col gap-4 p-4 md:p-6', className)}>{children}</div>
            </SidebarInset>
            {/* The reader and the guided player keep the whole screen. */}
            {page.component !== 'Lessons/Show' && page.component !== 'Guided/Play' && <OnboardingBuddy />}
        </SidebarProvider>
    );
}

/** Whether the browser is online; sends queued changes when it reconnects. */
function useOnline() {
    const [online, setOnline] = useState(true);

    useEffect(() => {
        const update = () => {
            setOnline(navigator.onLine);
            if (navigator.onLine) {
                void flushQueue();
            }
        };
        update();
        window.addEventListener('online', update);
        window.addEventListener('offline', update);

        return () => {
            window.removeEventListener('online', update);
            window.removeEventListener('offline', update);
        };
    }, []);

    return online;
}
