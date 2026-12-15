import { Link } from '@inertiajs/react';
import { BookIcon, PlusIcon } from '@/components/icons';

import { LessonList } from '@/components/lesson-list';
import { Illustration } from '@/components/illustration';
import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { InsetCard } from '@/components/ui/inset-card';
import AppLayout from '@/layouts/app-layout';
import { useI18n } from '@/lib/i18n';
import type { Course, LessonSummary } from '@/types/lessons';

export default function Index({ lessons, courses }: { lessons: LessonSummary[]; courses: Course[] }) {
    const { t, plural } = useI18n();
    const add = (
        <Button size="sm" nativeButton={false} render={<Link href="/lessons/create" />}>
            <PlusIcon />
            {t.app.library.add}
        </Button>
    );

    if (lessons.length === 0 && courses.length === 0) {
        return (
            <AppLayout title={t.app.nav.library}>
                <Empty className="mx-auto max-w-lg">
                    <EmptyHeader>
                        <EmptyMedia>
                            <Illustration name="books" className="w-32 -rotate-3" />
                        </EmptyMedia>
                        <EmptyTitle>{t.app.library.emptyTitle}</EmptyTitle>
                        <EmptyDescription>{t.app.library.emptyHint}</EmptyDescription>
                    </EmptyHeader>
                    <EmptyContent>{add}</EmptyContent>
                </Empty>
            </AppLayout>
        );
    }

    return (
        <AppLayout title={t.app.nav.library} actions={add}>
            <div className="mx-auto grid w-full max-w-5xl gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
                <InsetCard
                    title={t.app.library.lessons}
                    description={plural(t.app.library.lessonCount, lessons.length)}
                >
                    {lessons.length > 0 ? (
                        <LessonList lessons={lessons} />
                    ) : (
                        <p className="text-muted-foreground">{t.app.library.noLessons}</p>
                    )}
                </InsetCard>
                <InsetCard title={t.app.library.books} description={plural(t.app.library.bookCount, courses.length)}>
                    {courses.length > 0 ? (
                        <ul className="-mx-2 flex flex-col">
                            {courses.map((course) => (
                                <li key={course.id}>
                                    <Link
                                        href={`/courses/${course.id}`}
                                        className="flex items-center gap-3 rounded-lg px-2 py-2 hover:bg-muted/70"
                                    >
                                        <span className="flex h-10 w-8 shrink-0 items-center justify-center rounded-sm border bg-linear-to-br from-muted to-background text-muted-foreground shadow-xs">
                                            <BookIcon className="size-3.5" />
                                        </span>
                                        <span className="flex min-w-0 flex-col">
                                            <span className="truncate font-medium">{course.title}</span>
                                            <span className="truncate text-xs text-muted-foreground">
                                                {[
                                                    course.author,
                                                    plural(t.app.library.chapterCount, course.lessons_count ?? 0),
                                                ]
                                                    .filter(Boolean)
                                                    .join(' · ')}
                                            </span>
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <p className="text-muted-foreground">{t.app.library.noBooks}</p>
                    )}
                </InsetCard>
            </div>
        </AppLayout>
    );
}
