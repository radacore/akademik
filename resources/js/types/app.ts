export interface AuthUser {
    id: number;
    username: string;
    nim: string | null;
    email: string | null;
    name: string;
    role: 'student' | 'lecturer';
    role_label: string;
    classroom_id: number | null;
    classroom_code: string;
    study_program: string;
    must_change_password: boolean;
}

export interface SharedPageProps {
    name?: string;
    status?: string | null;
    auth: {
        user: AuthUser | null;
    };
    [key: string]: unknown;
}

export interface Classroom {
    id: number;
    code: string;
    name: string;
    study_program: string;
    cohort_year: number;
    academic_term: string;
    is_active: boolean;
}

export interface CourseProgressSummary {
    completed_required: number;
    total_required: number;
    bonus_completed: number;
    percent: number;
    active_meetings_count: number;
    completed_meetings: number;
    has_pre_uts_lessons: boolean;
    has_post_uts_lessons: boolean;
    pre_uts_done: boolean;
    post_uts_done: boolean;
    extension_done: boolean;
    has_showcase: boolean;
    showcase_count: number;
    resume_lesson_id: number | null;
}

export function formatDateTimeID(iso?: string | null): string {
    if (!iso) return 'Belum pernah';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return iso;
    return new Intl.DateTimeFormat('id-ID', {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    }).format(d);
}
