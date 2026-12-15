export type LessonKind = 'text' | 'article' | 'book' | 'youtube' | 'audio';

export interface LessonSummary {
    id: number;
    title: string;
    kind: LessonKind;
    status: 'ready' | 'processing' | 'failed';
    course_id: number | null;
    position: number;
    opened_at: string | null;
    completed_at: string | null;
    created_at: string;
    sentences_count?: number;
}

export interface Course {
    id: number;
    title: string;
    author: string | null;
    lessons_count?: number;
    updated_at: string;
}
