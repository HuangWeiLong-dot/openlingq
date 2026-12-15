import { Head, usePage } from '@inertiajs/react';
import { LanguagesIcon } from 'lucide-react';

import { UserMenu } from '@/components/user-menu';
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { useI18n } from '@/lib/i18n';

export default function Dashboard() {
    const { name, auth } = usePage().props;
    const { t, format } = useI18n();
    const user = auth.user;

    if (!user) {
        return null;
    }

    return (
        <>
            <Head title={t.dashboard.title} />

            <div className="min-h-svh bg-muted/40">
                <header className="flex items-center justify-between border-b bg-background px-6 py-2">
                    <div className="flex items-center gap-2 font-medium">
                        <span className="flex size-7 items-center justify-center rounded-md bg-primary text-primary-foreground">
                            <LanguagesIcon className="size-4" />
                        </span>
                        {name}
                    </div>

                    <UserMenu user={user} />
                </header>

                <main className="mx-auto max-w-3xl p-6">
                    <Card>
                        <CardHeader>
                            <CardTitle>{format(t.dashboard.welcome, { name: user.name })}</CardTitle>
                            <CardDescription>
                                {format(
                                    user.provider === 'google'
                                        ? t.dashboard.signedInWithGoogle
                                        : t.dashboard.signedInAs,
                                    {
                                        email: user.email,
                                    },
                                )}
                            </CardDescription>
                        </CardHeader>
                    </Card>
                </main>
            </div>
        </>
    );
}
