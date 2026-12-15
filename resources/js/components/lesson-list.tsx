import { Link } from '@inertiajs/react';
import {
    BookIcon,
    CircleCheckIcon,
    FileTextIcon,
    HeadphonesIcon,
    NewspaperIcon,
    TriangleAlertIcon,
    YoutubeIcon,
} from '@/components/icons';

import { Spinner } from '@/components/ui/spinner';

import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';
import type { LessonKind, LessonSummary } from '@/types/lessons';

export const kindIcons: Record<LessonKind, typeof FileTextIcon> = {
    text: FileTextIcon,
    article: NewspaperIcon,
    book: BookIcon,
    youtube: YoutubeIcon,
    audio: HeadphonesIcon,
};

/** A list of lessons, each linking to the reader. */
export function LessonList({ lessons, numbered = false }: { lessons: LessonSummary[]; numbered?: boolean }) {
    const { t, date } = useI18n();

    return (
        <ul className="-mx-2 flex flex-col">
            {lessons.map((lesson, index) => {
                const Icon = kindIcons[lesson.kind];

                return (
                    <li key={lesson.id}>
                        <Link
                            href={`/lessons/${lesson.id}`}
                            className="flex items-center gap-3 rounded-lg px-2 py-2 hover:bg-muted/70"
                        >
                            {numbered ? (
                                <span className="w-6 text-right text-xs text-muted-foreground tabular-nums">
                                    {index + 1}
                                </span>
                            ) : (
                                <span className="flex size-8 shrink-0 items-center justify-center rounded-md border bg-background text-muted-foreground">
                                    <Icon className="size-4" />
                                </span>
                            )}
                            <span className="flex min-w-0 flex-1 flex-col">
                                <span className="truncate font-medium">{lesson.title}</span>
                                <span className="text-xs text-muted-foreground">
                                    {t.app.kinds[lesson.kind]}
                                    {lesson.opened_at && <> · {date(lesson.opened_at, { dateStyle: 'medium' })}</>}
                                </span>
                            </span>
                            <span className={cn('text-muted-foreground')}>
                                {lesson.status === 'processing' && <Spinner label={t.app.reader.processing} />}
                                {lesson.status === 'failed' && (
                                    <TriangleAlertIcon
                                        className="size-4 text-destructive"
                                        aria-label={t.app.reader.failed}
                                    />
                                )}
                                {lesson.status === 'ready' && lesson.completed_at && (
                                    <CircleCheckIcon
                                        className="size-4 text-emerald-600 dark:text-emerald-400"
                                        aria-label={t.app.reader.completed}
                                    />
                                )}
                            </span>
                        </Link>
                    </li>
                );
            })}
        </ul>
    );
}
