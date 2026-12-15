import { Link } from '@inertiajs/react';
import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from 'recharts';

import { AccountBadges, AccountName, AdminLog, type LogEntry, useAgo } from '@/components/admin/admin';
import { ArrowRightIcon } from '@/components/icons';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { ChartContainer, ChartTooltip, ChartTooltipContent, type ChartConfig } from '@/components/ui/chart';
import { InsetCard } from '@/components/ui/inset-card';
import AppLayout from '@/layouts/app-layout';
import { useI18n } from '@/lib/i18n';
import type { User } from '@/types/inertia';

interface Stats {
    users: number;
    new_week: number;
    new_month: number;
    active_day: number;
    active_week: number;
    admins: number;
    suspended: number;
    discord: number;
    subscribers: number;
    lessons: number;
    words: number;
    reviews_week: number;
}

interface Setup {
    version: string;
    registration: boolean;
    search_indexing: boolean;
    billing: boolean;
    google: boolean;
    discord: boolean;
    transcription: boolean;
}

const chartConfig = { count: { label: 'Sign-ups', color: 'var(--chart-2)' } } satisfies ChartConfig;

export default function Overview({
    stats,
    signups,
    recent,
    log,
    setup,
}: {
    stats: Stats;
    signups: { day: string; count: number }[];
    recent: User[];
    log: LogEntry[];
    setup: Setup;
}) {
    const { t, number, date, format } = useI18n();
    const a = t.app.admin;
    const ago = useAgo();

    const tiles = [
        { label: a.stats.users, value: stats.users, hint: format(a.newMonth, { count: number(stats.new_month) }) },
        { label: a.stats.newWeek, value: stats.new_week },
        { label: a.stats.activeDay, value: stats.active_day },
        { label: a.stats.activeWeek, value: stats.active_week },
        { label: a.stats.lessons, value: stats.lessons },
        { label: a.stats.words, value: stats.words },
        { label: a.stats.reviewsWeek, value: stats.reviews_week },
        // Fills the last slot of the grid: subscribers when billing is on.
        setup.billing
            ? { label: a.stats.subscribers, value: stats.subscribers }
            : { label: a.filters.admins, value: stats.admins },
    ];
    const switches: [string, boolean][] = [
        [a.setup.registration, setup.registration],
        [a.setup.google, setup.google],
        [a.setup.discord, setup.discord],
        [a.setup.billing, setup.billing],
        [a.setup.transcription, setup.transcription],
        [a.setup.searchIndexing, setup.search_indexing],
    ];

    return (
        <AppLayout title={t.app.nav.overview} parent={t.app.nav.admin}>
            <div className="mx-auto grid w-full max-w-6xl gap-4">
                <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                    {tiles.map((tile) => (
                        <div key={tile.label} className="flex flex-col gap-1 rounded-xl border bg-card p-4 shadow-xs">
                            <span className="text-sm text-muted-foreground">{tile.label}</span>
                            <span className="text-2xl font-semibold tracking-tight tabular-nums">
                                {number(tile.value)}
                            </span>
                            {tile.hint && <span className="text-xs text-muted-foreground">{tile.hint}</span>}
                        </div>
                    ))}
                </div>

                <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_22rem]">
                    <InsetCard title={a.signups} description={a.signupsHint}>
                        <ChartContainer config={chartConfig} className="aspect-auto h-56 w-full">
                            <BarChart data={signups} margin={{ left: 0, right: 8, top: 8 }}>
                                <CartesianGrid vertical={false} />
                                <XAxis
                                    dataKey="day"
                                    tickLine={false}
                                    axisLine={false}
                                    minTickGap={32}
                                    tickFormatter={(day: string) =>
                                        date(day + 'T00:00:00', { month: 'short', day: 'numeric' })
                                    }
                                />
                                <YAxis width={32} tickLine={false} axisLine={false} allowDecimals={false} />
                                <ChartTooltip
                                    cursor={false}
                                    content={
                                        <ChartTooltipContent
                                            labelFormatter={(_, payload) => {
                                                const day = payload?.[0]?.payload?.day as string | undefined;

                                                return day ? date(day + 'T00:00:00', { dateStyle: 'medium' }) : '';
                                            }}
                                        />
                                    }
                                />
                                <Bar dataKey="count" name={a.signups} fill="var(--color-count)" radius={4} />
                            </BarChart>
                        </ChartContainer>
                    </InsetCard>

                    <InsetCard title={a.setup.title} description={a.setup.description}>
                        <dl className="grid gap-2.5 text-sm">
                            {switches.map(([label, on]) => (
                                <div key={label} className="flex items-center justify-between gap-3">
                                    <dt className="text-muted-foreground">{label}</dt>
                                    <dd>
                                        <Badge variant={on ? 'default' : 'outline'}>
                                            {on ? a.setup.on : a.setup.off}
                                        </Badge>
                                    </dd>
                                </div>
                            ))}
                            <div className="flex items-center justify-between gap-3">
                                <dt className="text-muted-foreground">{a.setup.version}</dt>
                                <dd className="font-mono text-xs">{setup.version}</dd>
                            </div>
                        </dl>
                    </InsetCard>
                </div>

                <div className="grid gap-4 lg:grid-cols-2">
                    <InsetCard
                        title={a.recent}
                        action={
                            <Button
                                variant="ghost"
                                size="sm"
                                nativeButton={false}
                                render={<Link href="/admin/users" />}
                            >
                                {a.seeAll}
                                <ArrowRightIcon />
                            </Button>
                        }
                    >
                        <ul className="grid gap-3">
                            {recent.map((account) => (
                                <li key={account.id} className="flex items-center justify-between gap-3">
                                    <AccountName account={account} />
                                    <span className="flex shrink-0 items-center gap-2 text-xs text-muted-foreground">
                                        <AccountBadges account={{ is_admin: account.is_admin, suspended_at: null }} />
                                        {ago(account.created_at)}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    </InsetCard>

                    <InsetCard title={a.log}>
                        <AdminLog entries={log} />
                    </InsetCard>
                </div>
            </div>
        </AppLayout>
    );
}
