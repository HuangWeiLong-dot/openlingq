import { router, usePage } from '@inertiajs/react';

import { DiscordLogo } from '@/components/discord-logo';
import { Button } from '@/components/ui/button';
import { InsetCard } from '@/components/ui/inset-card';
import AppLayout from '@/layouts/app-layout';
import { useI18n } from '@/lib/i18n';
import { DISCORD_URL } from '@/lib/links';

export default function Discord() {
    const { auth, name } = usePage().props;
    const { t, format } = useI18n();
    const d = t.app.discord;
    const username = auth.user?.discord_username;

    return (
        <AppLayout title={t.app.nav.discord}>
            <div className="mx-auto grid w-full max-w-3xl gap-4">
                <InsetCard
                    title={
                        <span className="flex items-center gap-2">
                            <DiscordLogo className="size-4 text-[#5865F2] dark:text-[#949cf7]" />
                            {d.title}
                        </span>
                    }
                    description={format(d.description, { name })}
                    action={
                        username ? (
                            <Button size="sm" variant="outline" onClick={() => router.delete('/settings/discord')}>
                                {d.disconnect}
                            </Button>
                        ) : (
                            // A plain link: Discord's consent screen is a full page load.
                            <Button size="sm" nativeButton={false} render={<a href="/settings/discord/connect" />}>
                                {d.connect}
                            </Button>
                        )
                    }
                >
                    <p className="text-sm text-muted-foreground">
                        {username ? format(d.connectedAs, { username }) : d.notConnected}
                    </p>
                </InsetCard>
                <p className="text-center text-sm text-muted-foreground">
                    <a href={DISCORD_URL} target="_blank" rel="noreferrer" className="text-link">
                        {d.join}
                    </a>
                </p>
            </div>
        </AppLayout>
    );
}
