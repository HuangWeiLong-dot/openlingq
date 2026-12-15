import { Link } from '@inertiajs/react';

import { FaceAvatar } from '@/components/face-avatar';
import { Badge } from '@/components/ui/badge';
import { useI18n } from '@/lib/i18n';
import type { User } from '@/types/inertia';

export interface Account extends User {
    suspended_at: string | null;
    last_seen_at: string | null;
    lessons: number;
    words: number;
}

export interface LogEntry {
    id: number;
    action: 'promoted' | 'demoted' | 'suspended' | 'unsuspended' | 'deleted';
    user_id: number | null;
    user_email: string;
    admin_name: string | null;
    created_at: string;
}

/** An account's face, name and email, linking to its page. */
export function AccountName({ account, you }: { account: User; you?: boolean }) {
    const { t } = useI18n();

    return (
        <Link href={`/admin/users/${account.id}`} className="flex min-w-0 items-center gap-3">
            <FaceAvatar name={account.name} size={32} />
            <span className="grid min-w-0 leading-tight">
                <span className="flex items-center gap-1.5 truncate font-medium">
                    {account.name}
                    {you && (
                        <span className="text-xs font-normal text-muted-foreground">({t.app.admin.badges.you})</span>
                    )}
                </span>
                <span className="truncate text-xs text-muted-foreground">{account.email}</span>
            </span>
        </Link>
    );
}

export function AccountBadges({ account }: { account: Pick<Account, 'is_admin' | 'suspended_at'> }) {
    const { t } = useI18n();

    return (
        <>
            {account.is_admin && <Badge>{t.app.admin.badges.admin}</Badge>}
            {account.suspended_at && <Badge variant="destructive">{t.app.admin.badges.suspended}</Badge>}
        </>
    );
}

/** "Last seen" as a short relative time: 5 min ago, yesterday, 3 weeks ago. */
export function useAgo() {
    const { locale, t } = useI18n();
    const rtf = new Intl.RelativeTimeFormat(locale, { numeric: 'auto', style: 'short' });

    return (value: string | null) => {
        if (!value) {
            return t.app.admin.never;
        }
        const seconds = (new Date(value).getTime() - Date.now()) / 1000;
        const units: [Intl.RelativeTimeFormatUnit, number][] = [
            ['year', 31536000],
            ['month', 2592000],
            ['week', 604800],
            ['day', 86400],
            ['hour', 3600],
            ['minute', 60],
        ];
        for (const [unit, size] of units) {
            if (Math.abs(seconds) >= size) {
                return rtf.format(Math.round(seconds / size), unit);
            }
        }

        return rtf.format(0, 'minute');
    };
}

export function AdminLog({ entries }: { entries: LogEntry[] }) {
    const { t, format } = useI18n();
    const ago = useAgo();

    if (entries.length === 0) {
        return <p className="text-sm text-muted-foreground">{t.app.admin.logEmpty}</p>;
    }

    return (
        <ol className="grid gap-3">
            {entries.map((entry) => (
                <li key={entry.id} className="flex items-baseline justify-between gap-3 text-sm">
                    <span className="min-w-0">
                        {format(t.app.admin.actions[entry.action], {
                            admin: entry.admin_name ?? t.app.admin.someone,
                            user: entry.user_email,
                        })}
                    </span>
                    <span className="shrink-0 text-xs text-muted-foreground">{ago(entry.created_at)}</span>
                </li>
            ))}
        </ol>
    );
}
