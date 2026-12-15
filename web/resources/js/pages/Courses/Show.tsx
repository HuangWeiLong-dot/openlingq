import { router } from '@inertiajs/react';
import { Trash2Icon } from '@/components/icons';

import { LessonList } from '@/components/lesson-list';
import { Button } from '@/components/ui/button';
import { InsetCard } from '@/components/ui/inset-card';
import { Progress } from '@/components/ui/progress';
import AppLayout from '@/layouts/app-layout';
import { useI18n } from '@/lib/i18n';
import type { Course, LessonSummary } from '@/types/lessons';

export default function Show({ course, lessons }: { course: Course; lessons: LessonSummary[] }) {
    const { t, format, plural } = useI18n();
    const done = lessons.filter((l) => l.completed_at).length;
    const percent = lessons.length ? Math.round((done / lessons.length) * 100) : 0;

    return (
        <AppLayout
            title={course.title}
            parent={t.app.nav.library}
            actions={
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={t.app.library.deleteBook}
                    onClick={() => confirm(t.app.library.deleteBookConfirm) && router.delete(`/courses/${course.id}`)}
                >
                    <Trash2Icon />
                </Button>
            }
        >
            <div className="mx-auto w-full max-w-3xl">
                <InsetCard
                    title={course.title}
                    description={[course.author, plural(t.app.library.chapterCount, lessons.length)]
                        .filter(Boolean)
                        .join(' · ')}
                    footer={
                        <span className="flex w-full items-center gap-3">
                            <Progress value={percent} className="max-w-48" />
                            {format(t.app.library.chaptersRead, { done, total: lessons.length })}
                        </span>
                    }
                >
                    <LessonList lessons={lessons} numbered />
                </InsetCard>
            </div>
        </AppLayout>
    );
}
