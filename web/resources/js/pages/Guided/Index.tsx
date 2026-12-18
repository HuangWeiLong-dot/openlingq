import { Link, usePage } from '@inertiajs/react';

import { StudyStatsCard } from '@/components/guided/study-stats';
import { ArrowRightIcon } from '@/components/icons';
import { Illustration } from '@/components/illustration';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InsetCard } from '@/components/ui/inset-card';
import { Progress } from '@/components/ui/progress';
import AppLayout from '@/layouts/app-layout';
import { useI18n, useLanguageName } from '@/lib/i18n';
import type { CourseSummary, StudyStats } from '@/types/guided';

export default function Index({
    courses,
    stats,
    goals,
}: {
    courses: CourseSummary[];
    stats: StudyStats;
    goals: number[];
}) {
    const { t } = useI18n();

    return (
        <AppLayout title={t.app.guided.title}>
            <div className="mx-auto grid w-full max-w-6xl gap-4 lg:grid-cols-[minmax(0,1fr)_22rem] lg:items-start">
                <div className="flex flex-col gap-4">
                    <p className="max-w-prose text-pretty text-muted-foreground">{t.app.guided.intro}</p>
                    {courses.length === 0 ? (
                        <Empty className="border">
                            <EmptyHeader>
                                <EmptyMedia>
                                    <Illustration name="paper-boat" className="w-24 -rotate-3" />
                                </EmptyMedia>
                                <EmptyTitle>{t.app.guided.empty}</EmptyTitle>
                                <EmptyDescription>{t.app.guided.emptyHint}</EmptyDescription>
                            </EmptyHeader>
                        </Empty>
                    ) : (
                        <ul className="grid gap-4 md:grid-cols-2">
                            {courses.map((course) => (
                                <li key={course.id} className="flex">
                                    <CourseCard course={course} />
                                </li>
                            ))}
                        </ul>
                    )}
                </div>
                <StudyStatsCard stats={stats} goals={goals} />
            </div>
        </AppLayout>
    );
}

function CourseCard({ course }: { course: CourseSummary }) {
    const { t, format, plural, locale } = useI18n();
    const { auth } = usePage().props;
    const languageName = useLanguageName();
    const name = languageName(course.language, course.language);
    const inSentence = locale === 'en' ? name : name.toLocaleLowerCase(locale);
    const percent = course.lessons_count ? Math.round((course.completed_count / course.lessons_count) * 100) : 0;
    const started = course.completed_count > 0 || course.enrolled;

    return (
        <InsetCard
            className="w-full"
            title={
                <Link href={`/guided/courses/${course.slug}`} className="hover:underline">
                    <span lang="en">{course.title}</span>
                </Link>
            }
            description={course.description}
            action={<Badge variant="secondary">{course.cefr}</Badge>}
            footer={
                <span className="flex w-full items-center gap-3">
                    <Progress
                        value={percent}
                        className="max-w-40"
                        aria-label={format(t.app.guided.progress, {
                            done: course.completed_count,
                            total: course.lessons_count,
                        })}
                    />
                    <span className="tabular-nums">
                        {format(t.app.guided.progress, { done: course.completed_count, total: course.lessons_count })}
                    </span>
                </span>
            }
        >
            <p className="text-sm text-muted-foreground">
                {[
                    plural(t.app.guided.units, course.units_count),
                    plural(t.app.guided.lessons, course.lessons_count),
                    t.app.guided.taughtFrom,
                ].join(' · ')}
            </p>
            {auth.user?.study_language !== course.language && (
                <p className="text-sm text-muted-foreground">
                    {format(t.app.guided.otherLanguage, { language: inSentence })}
                </p>
            )}
            <Button
                className="self-start"
                nativeButton={false}
                render={<Link href={`/guided/courses/${course.slug}`} />}
            >
                {started ? t.app.guided.continue : t.app.guided.start}
                <ArrowRightIcon />
            </Button>
        </InsetCard>
    );
}
