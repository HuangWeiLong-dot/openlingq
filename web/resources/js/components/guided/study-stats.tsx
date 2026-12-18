import { router } from '@inertiajs/react';
import { useState } from 'react';

import { CheckIcon, FlameIcon, SnowflakeIcon, TargetIcon } from '@/components/icons';
import { InsetCard } from '@/components/ui/inset-card';
import { NativeSelect } from '@/components/ui/native-select';
import { Progress } from '@/components/ui/progress';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';
import type { StudyStats } from '@/types/guided';

/** The reader's time zone, so "today" on the server is today where they are. */
export function timeZone(): string | undefined {
    try {
        return Intl.DateTimeFormat().resolvedOptions().timeZone;
    } catch {
        return undefined;
    }
}

/** The streak, today's XP against the daily goal, and the last seven days. */
export function StudyStatsCard({ stats, goals }: { stats: StudyStats; goals?: number[] }) {
    const { t, plural, format, number } = useI18n();
    const copy = t.app.guided.stats;

    return (
        <InsetCard
            title={
                <span className="flex items-center gap-2">
                    <FlameIcon
                        className={cn(
                            'size-5',
                            stats.streak > 0 ? 'text-orange-600 dark:text-orange-400' : 'text-muted-foreground',
                        )}
                    />
                    {plural(copy.streak, stats.streak)}
                </span>
            }
            description={
                stats.studied_today || stats.streak === 0
                    ? format(copy.longest, { count: stats.longest })
                    : copy.studyToday
            }
            footer={
                <>
                    <span className="flex items-center gap-1.5" title={copy.freezesHint}>
                        <SnowflakeIcon className="size-4" />
                        {plural(copy.freezes, stats.freezes)}
                    </span>
                    <span>{format(copy.totalXP, { count: number(stats.total_xp) })}</span>
                </>
            }
        >
            <div className="flex flex-col gap-2">
                <div className="flex items-center justify-between gap-2 text-sm">
                    <span className="flex items-center gap-1.5 font-medium">
                        <TargetIcon className="size-4" />
                        {stats.goal_met ? copy.goalMet : copy.today}
                    </span>
                    <span className="text-muted-foreground tabular-nums">
                        {format(copy.goal, { xp: number(stats.today_xp), goal: number(stats.daily_goal) })}
                    </span>
                </div>
                <Progress
                    value={Math.min(100, (stats.today_xp / Math.max(1, stats.daily_goal)) * 100)}
                    aria-label={format(copy.goal, { xp: stats.today_xp, goal: stats.daily_goal })}
                />
            </div>
            <Week stats={stats} />
            {goals && <GoalPicker goal={stats.daily_goal} goals={goals} />}
        </InsetCard>
    );
}

function Week({ stats }: { stats: StudyStats }) {
    const { t, format, date } = useI18n();
    const copy = t.app.guided.stats;

    return (
        <div>
            <h3 className="sr-only">{copy.week}</h3>
            <ol className="grid grid-cols-7 gap-1.5">
                {stats.week.map((day) => {
                    const name = date(day.day + 'T00:00:00', { weekday: 'long' });
                    const label = day.frozen
                        ? format(copy.dayFrozen, { day: name })
                        : format(copy.dayXP, { day: name, xp: day.xp }) + (day.goal_met ? `, ${copy.dayGoalMet}` : '');

                    return (
                        <li key={day.day} className="flex flex-col items-center gap-1 text-xs text-muted-foreground">
                            <span aria-hidden="true">{date(day.day + 'T00:00:00', { weekday: 'narrow' })}</span>
                            <span
                                className={cn(
                                    'flex size-7 items-center justify-center rounded-full border',
                                    day.goal_met &&
                                        'border-orange-500 bg-orange-500/15 text-orange-700 dark:text-orange-300',
                                    !day.goal_met && day.xp > 0 && 'border-dashed border-orange-500/60',
                                    day.frozen && 'border-sky-500 bg-sky-500/15 text-sky-700 dark:text-sky-300',
                                )}
                            >
                                {day.frozen ? (
                                    <SnowflakeIcon className="size-3.5" />
                                ) : day.goal_met ? (
                                    <CheckIcon className="size-3.5" />
                                ) : day.xp > 0 ? (
                                    <span className="text-[10px] tabular-nums">{day.xp}</span>
                                ) : null}
                            </span>
                            <span className="sr-only">{label}</span>
                        </li>
                    );
                })}
            </ol>
        </div>
    );
}

function GoalPicker({ goal, goals }: { goal: number; goals: number[] }) {
    const { t, format } = useI18n();
    const copy = t.app.guided.stats;
    const [saving, setSaving] = useState(false);

    return (
        <div className="flex flex-wrap items-center justify-between gap-2">
            <label htmlFor="daily-goal" className="flex flex-col text-sm">
                <span className="font-medium">{copy.goalLabel}</span>
                <span className="text-xs text-muted-foreground">{copy.goalHint}</span>
            </label>
            <NativeSelect
                id="daily-goal"
                size="sm"
                value={goal}
                disabled={saving}
                onChange={(event) => {
                    setSaving(true);
                    router.put(
                        '/guided/goal',
                        { daily_goal: Number(event.target.value), time_zone: timeZone() },
                        { preserveScroll: true, onFinish: () => setSaving(false) },
                    );
                }}
            >
                {goals.map((xp) => (
                    <option key={xp} value={xp}>
                        {format(copy.goalOption, { xp })}
                    </option>
                ))}
            </NativeSelect>
        </div>
    );
}
