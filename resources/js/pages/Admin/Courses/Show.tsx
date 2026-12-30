import { Link, router, usePage } from '@inertiajs/react';
import {
    ArrowLeft,
    BookOpen,
    Download,
    Info,
    Layers,
    Plus,
    ShieldCheck,
    Sparkles,
    Upload,
} from 'lucide-react';
import { useState } from 'react';

import { type ManagedChapter, type ManagedLesson, MeetingManager } from '../../../components/MeetingManager';
import { StatusBadge } from '../../../components/StatusBadge';
import { AppLayout } from '../../../layouts/AppLayout';
import { type Classroom, formatDateTimeID, type SharedPageProps } from '../../../types/app';

interface ChapterControlRow {
    chapter_id: number;
    meeting_number: number;
    title: string;
    chapter_type: string;
    allow_code_copy: boolean;
    lesson_count: number;
    is_unlocked: boolean;
    lessons: ManagedLesson[];
}

interface SharedClassRow {
    course_id: number;
    course_title: string;
    classroom_code: string;
}

interface StudentProgressRow {
    user_id: number;
    nim: string;
    name: string;
    completed_required: number;
    total_required: number;
    bonus_completed: number;
    percent: number;
    total_attempts: number;
    has_showcase: boolean;
    last_login_at: string | null;
}

interface Props {
    course: {
        id: number;
        title: string;
        code: string | null;
        schedule_text: string | null;
        curriculum_track: string;
        require_quiz_to_advance: boolean;
    };
    classroom: Classroom;
    curriculum: { id: number; title: string; ai_context?: string | null };
    chapters: ChapterControlRow[];
    sharedClasses: SharedClassRow[];
    studentProgress: StudentProgressRow[];
}

export default function CoursesShow({
    course,
    classroom,
    curriculum,
    chapters,
    sharedClasses,
    studentProgress,
}: Props) {
    const errors = (usePage<SharedPageProps>().props.errors ?? {}) as Record<string, string>;
    const [openCreateSignal, setOpenCreateSignal] = useState(0);

    const managedChapters: ManagedChapter[] = chapters.map((ch) => ({
        id: ch.chapter_id,
        meeting_number: ch.meeting_number,
        title: ch.title,
        chapter_type: ch.chapter_type,
        allow_code_copy: ch.allow_code_copy,
        is_unlocked: ch.is_unlocked,
        lessons: ch.lessons ?? [],
    }));

    function toggleQuizPolicy(requireQuiz: boolean) {
        router.put(
            `/admin/courses/${course.id}/quiz-policy`,
            { require_quiz_to_advance: requireQuiz },
            { preserveScroll: true },
        );
    }

    return (
        <AppLayout
            heroEyebrow={`Kelas ${classroom.code} (${classroom.study_program}) · ${curriculum.title}`}
            heroTitle={course.title}
            heroActions={
                <>
                    <Link
                        href="/admin/courses"
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white"
                    >
                        <ArrowLeft className="h-3.5 w-3.5" />
                        <span>Semua MK</span>
                    </Link>
                    <Link
                        href={`/courses/${course.id}/learn`}
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                    >
                        <BookOpen className="h-3.5 w-3.5" />
                        <span>Pratinjau Reader</span>
                    </Link>
                    <a
                        href={`/admin/courses/${course.id}/export`}
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                    >
                        <Download className="h-3.5 w-3.5" />
                        <span>Export CSV</span>
                    </a>
                    <button
                        type="button"
                        onClick={() => setOpenCreateSignal((n) => n + 1)}
                        className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                    >
                        <Plus className="h-3.5 w-3.5" />
                        <span>Buat Pertemuan</span>
                    </button>
                </>
            }
        >
            <div className="space-y-6">
                {sharedClasses.length > 0 && (
                    <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#0E4D45]/20 bg-[#ECF2F0]/80 px-5 py-3.5 text-xs text-[#0E4D45]">
                        <div className="flex items-start gap-2.5">
                            <Info className="mt-0.5 h-4 w-4 shrink-0" />
                            <span>
                                Paket materi ini juga digunakan oleh{' '}
                                <strong>
                                    {sharedClasses
                                        .map((sc) => `${sc.classroom_code} (${sc.course_title})`)
                                        .join(', ')}
                                </strong>
                                . Pertemuan &amp; modul yang Anda buat otomatis tersedia di kelas paralel tersebut, sedangkan status <strong>Terbuka / Draft</strong> tetap diatur terpisah per kelas.
                            </span>
                        </div>
                        <Link
                            href={`/admin/curriculums/${curriculum.id}`}
                            className="inline-flex shrink-0 items-center gap-1 rounded-full bg-white px-3.5 py-1.5 text-[11px] font-semibold text-[#0E4D45] shadow-2xs hover:bg-[#FAFBF9]"
                        >
                            <Layers className="h-3 w-3" />
                            <span>Pengaturan Paket Materi</span>
                        </Link>
                    </div>
                )}

                <MeetingManager
                    curriculumId={curriculum.id}
                    curriculumTitle={curriculum.title}
                    aiContext={curriculum.ai_context}
                    courseId={course.id}
                    classroomCode={classroom.code}
                    chapters={managedChapters}
                    errors={errors}
                    openCreateSignal={openCreateSignal}
                />

                <section className="card-surface flex flex-col justify-between gap-4 p-5 sm:flex-row sm:items-center">
                    <div className="flex items-start gap-3">
                        <span
                            className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl ${
                                course.require_quiz_to_advance
                                    ? 'bg-[#F6D87A] text-[#3B2E06]'
                                    : 'bg-[#ECF2F0] text-[#0E4D45]'
                            }`}
                        >
                            <ShieldCheck className="h-5 w-5" />
                        </span>
                        <div>
                            <div className="flex flex-wrap items-center gap-2">
                                <h2 className="text-sm font-semibold text-[#112420]">
                                    Aturan Mini Kuis &amp; Perpindahan Modul
                                </h2>
                                <span
                                    className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
                                        course.require_quiz_to_advance
                                            ? 'bg-[#F6D87A] text-[#3B2E06]'
                                            : 'bg-[#0E4D45] text-white'
                                    }`}
                                >
                                    {course.require_quiz_to_advance
                                        ? 'Wajib Isi Kuis untuk Lanjut'
                                        : 'Bisa Lewati (Kuis Menyusul)'}
                                </span>
                            </div>
                            <p className="mt-1 text-xs text-slate-600">
                                {course.require_quiz_to_advance
                                    ? 'Mode Ketat: Mahasiswa harus lulus Mini Kuis / Checkpoint pada modul aktif sebelum bisa lanjut ke modul berikutnya.'
                                    : 'Mode Fleksibel (Default): Mahasiswa bebas lanjut ke modul berikutnya tanpa mengisi kuis dulu; kuis tetap bisa dikerjakan menyusul kapan saja.'}
                            </p>
                        </div>
                    </div>

                    <div className="inline-flex shrink-0 items-center rounded-full border border-[#DCE4E0] bg-[#FAFBF9] p-1 text-xs font-semibold">
                        <button
                            type="button"
                            onClick={() => toggleQuizPolicy(false)}
                            className={`rounded-full px-4 py-1.5 transition-colors ${
                                !course.require_quiz_to_advance
                                    ? 'bg-[#0E4D45] text-white shadow-xs'
                                    : 'text-slate-600 hover:text-[#112420]'
                            }`}
                        >
                            Bisa Lewati
                        </button>
                        <button
                            type="button"
                            onClick={() => toggleQuizPolicy(true)}
                            className={`rounded-full px-4 py-1.5 transition-colors ${
                                course.require_quiz_to_advance
                                    ? 'bg-[#0E4D45] text-white shadow-xs'
                                    : 'text-slate-600 hover:text-[#112420]'
                            }`}
                        >
                            Wajib Kuis
                        </button>
                    </div>
                </section>

                <section className="card-surface overflow-hidden">
                    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#EEF2EF] px-6 py-4">
                        <div>
                            <div className="flex items-center gap-2">
                                <h2 className="text-base font-semibold text-[#112420]">
                                    Progres Mahasiswa Kelas {classroom.code} ({studentProgress.length})
                                </h2>
                                <StatusBadge status={course.curriculum_track} />
                            </div>
                            <p className="text-xs text-slate-500">
                                Hanya modul yang lulus Mini Kuis / Checkpoint yang dihitung selesai.
                            </p>
                        </div>
                        <Link
                            href={`/admin/classes/${classroom.id}/import`}
                            className="inline-flex items-center gap-1.5 rounded-full bg-[#ECF2F0] px-4 py-2 text-xs font-semibold text-[#0E4D45]"
                        >
                            <Upload className="h-3.5 w-3.5" />
                            <span>Import Mahasiswa ke {classroom.code}</span>
                        </Link>
                    </div>
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-[#EEF2EF] text-sm">
                            <thead className="bg-[#FAFBF9] text-left text-xs font-semibold text-slate-500">
                                <tr>
                                    <th className="px-6 py-3">NIM</th>
                                    <th className="px-4 py-3">Nama Mahasiswa</th>
                                    <th className="px-4 py-3">Modul Selesai</th>
                                    <th className="px-4 py-3">Progres</th>
                                    <th className="px-4 py-3">Percobaan Kuis</th>
                                    <th className="px-4 py-3">Showcase</th>
                                    <th className="px-6 py-3 text-right">Login Terakhir</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#F0F4F2]">
                                {studentProgress.length === 0 ? (
                                    <tr>
                                        <td colSpan={7} className="px-6 py-10 text-center text-xs text-slate-500">
                                            Belum ada mahasiswa pada kelas {classroom.code}.
                                        </td>
                                    </tr>
                                ) : (
                                    studentProgress.map((st) => (
                                        <tr key={st.user_id} className="hover:bg-[#F5F6F1]/70">
                                            <td className="px-6 py-3.5 font-mono text-xs font-semibold text-[#0E4D45]">
                                                {st.nim}
                                            </td>
                                            <td className="px-4 py-3.5 font-medium text-[#112420]">{st.name}</td>
                                            <td className="px-4 py-3.5 font-mono text-xs tabular-nums">
                                                {st.completed_required}/{st.total_required}
                                                {st.bonus_completed > 0 && (
                                                    <span className="ml-1.5 rounded-full bg-[#F6D87A] px-2 py-0.5 text-[10px] font-bold text-[#3B2E06]">
                                                        +{st.bonus_completed}
                                                    </span>
                                                )}
                                            </td>
                                            <td className="px-4 py-3.5">
                                                <div className="flex items-center gap-2">
                                                    <div className="h-2 w-20 overflow-hidden rounded-full bg-[#ECF2F0]">
                                                        <div
                                                            className="h-full rounded-full bg-[#0E4D45]"
                                                            style={{ width: `${st.percent}%` }}
                                                        />
                                                    </div>
                                                    <span className="font-mono text-xs font-bold text-[#0E4D45] tabular-nums">
                                                        {st.percent}%
                                                    </span>
                                                </div>
                                            </td>
                                            <td className="px-4 py-3.5 font-mono text-xs text-slate-600 tabular-nums">
                                                {st.total_attempts}x
                                            </td>
                                            <td className="px-4 py-3.5">
                                                {st.has_showcase ? (
                                                    <span className="inline-flex items-center gap-1 rounded-full bg-[#ECF2F0] px-2.5 py-0.5 text-[11px] font-semibold text-[#0E4D45]">
                                                        <Sparkles className="h-3 w-3" /> Sudah
                                                    </span>
                                                ) : (
                                                    <span className="text-xs text-slate-400">Belum</span>
                                                )}
                                            </td>
                                            <td className="px-6 py-3.5 text-right text-xs text-slate-500 tabular-nums">
                                                {formatDateTimeID(st.last_login_at)}
                                            </td>
                                        </tr>
                                    ))
                                )}
                            </tbody>
                        </table>
                    </div>
                </section>
            </div>
        </AppLayout>
    );
}
