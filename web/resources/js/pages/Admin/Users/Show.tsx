import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { type Account, AccountBadges, AdminLog, type LogEntry, useAgo } from '@/components/admin/admin';
import { FaceAvatar } from '@/components/face-avatar';
import { Trash2Icon, ShieldUserIcon } from '@/components/icons';
import {
    AlertDialog,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import { InsetCard } from '@/components/ui/inset-card';
import AppLayout from '@/layouts/app-layout';
import { useI18n, useLanguageName } from '@/lib/i18n';

interface Details {
    lessons: number;
    courses: number;
    known: number;
    learning: number;
    reviews: number;
    last_review_at: string | null;
    tokens: number;
    subscription: string | null;
}

export default function Show({
    account,
    details,
    log,
    self,
}: {
    account: Account;
    details: Details;
    log: LogEntry[];
    self: boolean;
}) {
    const { t, format, date, number } = useI18n();
    const { billing, languages } = usePage().props;
    const languageName = useLanguageName();
    const ago = useAgo();
    const a = t.app.admin;
    const d = a.details;
    const [busy, setBusy] = useState(false);

    const base = `/admin/users/${account.id}`;
    const send = (method: 'post' | 'delete', url: string) =>
        router.visit(url, {
            method,
            preserveScroll: true,
            onStart: () => setBusy(true),
            onFinish: () => setBusy(false),
        });

    const language = languages.find((l) => l.code === account.study_language);
    const rows: [string, string][] = [
        [d.studying, language ? languageName(language.code, language.name) : d.none],
        [d.signsIn, account.provider === 'google' ? 'Google' : d.password],
        ['Discord', account.discord_username ?? d.none],
        [d.joined, date(account.created_at, 'long')],
        [d.lastSeen, ago(account.last_seen_at)],
        [d.lessons, number(details.lessons)],
        [d.courses, number(details.courses)],
        [d.known, number(details.known)],
        [d.learning, number(details.learning)],
        [d.reviews, number(details.reviews)],
        [d.lastReview, ago(details.last_review_at)],
        [d.tokens, number(details.tokens)],
        ...(billing.enabled
            ? ([[d.plan, details.subscription && details.subscription !== 'none' ? details.subscription : d.free]] as [
                  string,
                  string,
              ][])
            : []),
    ];

    return (
        <AppLayout title={account.name} parent={t.app.nav.users}>
            <div className="mx-auto grid w-full max-w-5xl gap-4 lg:grid-cols-[minmax(0,1fr)_20rem]">
                <div className="grid content-start gap-4">
                    <div className="flex items-center gap-4 rounded-xl border bg-card p-4 shadow-xs">
                        <FaceAvatar name={account.name} size={48} />
                        <div className="grid min-w-0 gap-0.5">
                            <span className="flex flex-wrap items-center gap-2 text-lg font-semibold">
                                {account.name}
                                <AccountBadges account={account} />
                            </span>
                            <span className="truncate text-sm text-muted-foreground">{account.email}</span>
                        </div>
                    </div>

                    <InsetCard title={d.title}>
                        <dl className="grid gap-x-6 gap-y-2.5 text-sm sm:grid-cols-2">
                            {rows.map(([label, value]) => (
                                <div key={label} className="flex justify-between gap-3">
                                    <dt className="text-muted-foreground">{label}</dt>
                                    <dd className="truncate text-right font-medium">{value}</dd>
                                </div>
                            ))}
                        </dl>
                    </InsetCard>

                    <InsetCard title={a.history}>
                        <AdminLog entries={log} />
                    </InsetCard>
                </div>

                <div className="grid content-start gap-4">
                    {self ? (
                        <InsetCard title={a.role.title}>
                            <p className="text-sm text-muted-foreground">{a.self}</p>
                        </InsetCard>
                    ) : (
                        <>
                            <InsetCard title={a.role.title} description={a.role.description}>
                                <Button
                                    variant="outline"
                                    className="self-start"
                                    disabled={busy}
                                    onClick={() => send(account.is_admin ? 'delete' : 'post', `${base}/admin`)}
                                >
                                    <ShieldUserIcon />
                                    {account.is_admin ? a.role.demote : a.role.promote}
                                </Button>
                            </InsetCard>

                            <InsetCard
                                title={a.suspension.title}
                                description={
                                    account.suspended_at
                                        ? format(a.suspension.since, { date: date(account.suspended_at, 'long') })
                                        : a.suspension.description
                                }
                            >
                                <Button
                                    variant="outline"
                                    className="self-start"
                                    disabled={busy}
                                    onClick={() => send(account.suspended_at ? 'delete' : 'post', `${base}/suspension`)}
                                >
                                    {account.suspended_at ? a.suspension.unsuspend : a.suspension.suspend}
                                </Button>
                            </InsetCard>

                            <InsetCard title={a.deletion.title} description={a.deletion.description}>
                                <AlertDialog>
                                    <AlertDialogTrigger
                                        render={<Button variant="destructive" className="self-start" disabled={busy} />}
                                    >
                                        <Trash2Icon />
                                        {a.deletion.button}
                                    </AlertDialogTrigger>
                                    <AlertDialogContent>
                                        <AlertDialogHeader>
                                            <AlertDialogTitle>
                                                {format(a.deletion.confirmTitle, { name: account.name })}
                                            </AlertDialogTitle>
                                            <AlertDialogDescription>
                                                {format(a.deletion.confirmDescription, { email: account.email })}
                                            </AlertDialogDescription>
                                        </AlertDialogHeader>
                                        <AlertDialogFooter>
                                            <AlertDialogCancel>{a.deletion.cancel}</AlertDialogCancel>
                                            <Button
                                                variant="destructive"
                                                disabled={busy}
                                                onClick={() => send('delete', base)}
                                            >
                                                {a.deletion.confirm}
                                            </Button>
                                        </AlertDialogFooter>
                                    </AlertDialogContent>
                                </AlertDialog>
                            </InsetCard>
                        </>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}
