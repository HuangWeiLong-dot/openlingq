import { Link, router, usePage } from '@inertiajs/react';
import { ArrowRightIcon, PlayIcon, PlusIcon, RepeatIcon, RouteIcon } from '@/components/icons';
import { useState } from 'react';
import { Area, AreaChart, CartesianGrid, XAxis, YAxis } from 'recharts';

import { StudyStatsCard } from '@/components/guided/study-stats';
import { Illustration } from '@/components/illustration';
import { LessonList } from '@/components/lesson-list';
import { Button } from '@/components/ui/button';
import { ChartContainer, ChartTooltip, ChartTooltipContent, type ChartConfig } from '@/components/ui/chart';
import { InsetCard } from '@/components/ui/inset-card';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import { useI18n, useLanguageName } from '@/lib/i18n';
import { cn } from '@/lib/utils';
import type { CourseProgress, StudyStats } from '@/types/guided';
import type { LessonSummary } from '@/types/lessons';

interface Stats {
    known: number;
    learning: number;
    due: number;
    lessons: number;
    completed: number;
    reviewed_today: number;
    history: { day: string; total: number }[];
}

interface Props {
    stats: Stats | null;
    recent: LessonSummary[];
    study: StudyStats;
    guided: CourseProgress | null;
}

export default function Dashboard({ stats, recent, study, guided }: Props) {
    const { t } = useI18n();

    return (
        <AppLayout title={t.dashboard.title}>
            {stats ? <Progress stats={stats} recent={recent} study={study} guided={guided} /> : <ChooseLanguage />}
        </AppLayout>
    );
}

function ChooseLanguage() {
    const { languages, auth, errors } = usePage().props;
    const languageName = useLanguageName();
    const { t, format } = useI18n();
    const [pending, setPending] = useState<string | null>(null);

    return (
        <div className="mx-auto w-full max-w-3xl">
            <InsetCard
                title={format(t.dashboard.welcome, { name: auth.user?.name ?? '' })}
                description={t.app.onboarding.hint}
                action={<Illustration name="globe" className="-mt-2 -mb-6 w-12 rotate-6 sm:w-14" />}
            >
                <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
                    {languages.map((language) => (
                        <button
                            key={language.code}
                            type="button"
                            disabled={pending !== null}
                            onClick={() => {
                                setPending(language.code);
                                router.put(
                                    '/study-language',
                                    { language: language.code },
                                    { onFinish: () => setPending(null) },
                                );
                            }}
                            className={cn(
                                'flex items-center gap-3 rounded-lg border bg-background px-3 py-2.5 text-left text-sm transition-colors hover:border-foreground/30 hover:bg-muted/50 disabled:opacity-60',
                            )}
                        >
                            <span className="flex size-7 items-center justify-center rounded-md bg-muted text-[11px] font-semibold uppercase">
                                {language.code}
                            </span>
                            <span className="flex-1 font-medium">{languageName(language.code, language.name)}</span>
                            {pending === language.code && <Spinner />}
                        </button>
                    ))}
                </div>
                {errors.language && <p className="mt-3 text-sm text-destructive">{errors.language}</p>}
            </InsetCard>
        </div>
    );
}

const chartConfig = { total: { label: 'Known words', color: 'var(--chart-2)' } } satisfies ChartConfig;

function Progress({ stats, recent, study, guided }: Omit<Props, 'stats'> & { stats: Stats }) {
    const { t, number, date } = useI18n();
    const tiles = [
        { label: t.app.stats.known, value: stats.known },
        { label: t.app.stats.learning, value: stats.learning },
        { label: t.app.stats.lessons, value: stats.completed, of: stats.lessons },
        { label: t.app.stats.reviewedToday, value: stats.reviewed_today },
    ];

    return (
        <div className="mx-auto grid w-full max-w-6xl gap-4">
            <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                {tiles.map((tile) => (
                    <div key={tile.label} className="flex flex-col gap-1 rounded-xl border bg-card p-4 shadow-xs">
                        <span className="text-sm text-muted-foreground">{tile.label}</span>
                        <span className="text-2xl font-semibold tracking-tight tabular-nums">
                            {number(tile.value)}
                            {tile.of !== undefined && (
                                <span className="text-base font-normal text-muted-foreground">
                                    {' '}
                                    / {number(tile.of)}
                                </span>
                            )}
                        </span>
                    </div>
                ))}
            </div>

            <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_22rem]">
                <GuidedCard guided={guided} />
                <StudyStatsCard stats={study} />
            </div>

            <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_22rem]">
                <InsetCard title={t.app.stats.historyTitle} description={t.app.stats.historyHint}>
                    <ChartContainer config={chartConfig} className="aspect-auto h-56 w-full">
                        <AreaChart data={stats.history} margin={{ left: 0, right: 8, top: 8 }}>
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
                            <YAxis width={40} tickLine={false} axisLine={false} allowDecimals={false} />
                            <ChartTooltip
                                content={
                                    <ChartTooltipContent
                                        labelFormatter={(_, payload) => {
                                            const day = payload?.[0]?.payload?.day as string | undefined;

                                            return day ? date(day + 'T00:00:00', { dateStyle: 'medium' }) : '';
                                        }}
                                    />
                                }
                            />
                            <Area
                                dataKey="total"
                                name={t.app.stats.known}
                                type="monotone"
                                fill="var(--color-total)"
                                fillOpacity={0.15}
                                stroke="var(--color-total)"
                                strokeWidth={2}
                            />
                        </AreaChart>
                    </ChartContainer>
                </InsetCard>

                <InsetCard
                    title={t.app.nav.review}
                    description={stats.due > 0 ? t.app.review.dueHint : t.app.review.nothingDueHint}
                    footer={<span>{t.app.review.srsHint}</span>}
                    action={
                        <Illustration
                            name={stats.due > 0 ? 'star' : 'moon'}
                            className="-mt-1 w-12 rotate-6 motion-safe:transition-transform motion-safe:hover:rotate-0"
                        />
                    }
                >
                    <span className="text-4xl font-semibold tracking-tight tabular-nums">{number(stats.due)}</span>
                    <Button
                        className="self-start"
                        variant={stats.due > 0 ? 'default' : 'outline'}
                        disabled={stats.due === 0}
                        nativeButton={stats.due === 0}
                        render={stats.due > 0 ? <Link href="/review" /> : undefined}
                    >
                        <RepeatIcon />
                        {t.app.review.start}
                    </Button>
                </InsetCard>
            </div>

            <InsetCard
                title={t.app.dashboard.continue}
                action={
                    <Button variant="ghost" size="sm" nativeButton={false} render={<Link href="/lessons" />}>
                        {t.app.nav.library}
                        <ArrowRightIcon />
                    </Button>
                }
            >
                {recent.length > 0 ? (
                    <LessonList lessons={recent} />
                ) : (
                    <div className="flex flex-col items-start gap-3">
                        <Illustration name="books" className="w-24 -rotate-3" />
                        <p className="text-muted-foreground">{t.app.library.emptyHint}</p>
                        <Button size="sm" nativeButton={false} render={<Link href="/lessons/create" />}>
                            <PlusIcon />
                            {t.app.library.add}
                        </Button>
                    </div>
                )}
            </InsetCard>
        </div>
    );
}

/** The guided course to carry on with, or an invitation to start one. */
function GuidedCard({ guided }: { guided: CourseProgress | null }) {
    const { t, format } = useI18n();
    const copy = t.app.guided;

    return (
        <InsetCard
            title={guided ? guided.title : copy.dashboard.start}
            description={
                guided
                    ? format(copy.progress, { done: guided.completed_count, total: guided.lessons_count })
                    : copy.dashboard.startHint
            }
            action={<Illustration name="balloon-ride" className="-mt-1 w-12 -rotate-3" />}
        >
            {guided && guided.next && (
                <p className="text-sm">{format(copy.dashboard.next, { lesson: guided.next.title })}</p>
            )}
            {guided && !guided.next && <p className="text-sm">{copy.courseDone}</p>}
            <div className="flex flex-wrap gap-2">
                <Button
                    nativeButton={false}
                    render={<Link href={guided ? `/guided/courses/${guided.slug}` : '/guided'} />}
                >
                    {guided ? <PlayIcon /> : <RouteIcon />}
                    {guided ? copy.continue : copy.dashboard.browse}
                </Button>
                {guided && (
                    <Button variant="ghost" nativeButton={false} render={<Link href="/guided" />}>
                        {copy.allCourses}
                        <ArrowRightIcon />
                    </Button>
                )}
            </div>
        </InsetCard>
    );
}
