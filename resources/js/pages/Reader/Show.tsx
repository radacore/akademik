import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    ArrowDown,
    ArrowLeft,
    ArrowRight,
    ArrowUp,
    BookOpen,
    CheckCircle2,
    ChevronDown,
    ChevronRight,
    Circle,
    Clock,
    Code2,
    ExternalLink,
    Lock,
    Menu,
    Moon,
    Search,
    Sun,
    X,
} from 'lucide-react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { extractHeadings, MarkdownContent } from '../../components/MarkdownContent';
import { StatusBadge } from '../../components/StatusBadge';
import { ToastContainer } from '../../components/ToastContainer';
import type { Classroom, CourseProgressSummary, SharedPageProps } from '../../types/app';

interface SidebarLesson {
    id: number;
    slug: string;
    title: string;
    track: string;
    verification_type: string;
    is_completed: boolean;
    is_required: boolean;
    is_locked_by_quiz: boolean;
}

interface SidebarChapter {
    id: number;
    meeting_number: number;
    title: string;
    chapter_type: string;
    is_unlocked: boolean;
    completed_count: number;
    total_count: number;
    lessons: SidebarLesson[];
}

interface QuizOption {
    key: string;
    text: string;
}

interface PublicQuizQuestion {
    id: number;
    question_text: string;
    options: QuizOption[];
}

interface ActiveLesson {
    id: number;
    chapter_id: number;
    meeting_number: number;
    chapter_title: string;
    allow_code_copy: boolean;
    slug: string;
    title: string;
    content_md: string;
    attachment_path?: string | null;
    attachment_name?: string | null;
    track: string;
    verification_type: 'quiz' | 'checkpoint' | 'none';
    checkpoint_prompt: string | null;
    min_quiz_score: number;
    estimated_minutes: number;
    is_completed: boolean;
    attempts_count: number;
}

interface VerificationFeedback {
    passed: boolean;
    score_percent: number;
    correct_count: number;
    total_count: number;
    feedback?: { question_id: number; correct: boolean; explanation: string }[];
}

interface CourseInfo {
    id: number;
    title: string;
    curriculum_track: string;
    community_link: string | null;
    require_quiz_to_advance: boolean;
}

interface NavRef {
    id: number;
    slug: string;
    title: string;
}

interface Props {
    course: CourseInfo;
    classroom: Classroom;
    chapters: SidebarChapter[];
    lesson: ActiveLesson | null;
    questions: PublicQuizQuestion[];
    progress: CourseProgressSummary;
    prevLesson: NavRef | null;
    nextLesson: NavRef | null;
    lastVerification: VerificationFeedback | null;
    allLocked?: boolean;
}

export default function ReaderShow({
    course,
    classroom,
    chapters,
    lesson,
    questions,
    progress,
    prevLesson,
    nextLesson,
    lastVerification,
    allLocked = false,
}: Props) {
    const page = usePage<SharedPageProps>();
    const flash = (page.flash ?? {}) as Record<string, unknown>;
    const errors = (page.props.errors ?? {}) as Record<string, string>;

    const [dark, setDark] = useState(false);
    const [sidebarOpen, setSidebarOpen] = useState(false);
    const [searchOpen, setSearchOpen] = useState(false);
    const [searchQuery, setSearchQuery] = useState('');
    const [readingPct, setReadingPct] = useState(0);
    const [activeSectionId, setActiveSectionId] = useState<string>('');

    const [openChapters, setOpenChapters] = useState<Record<number, boolean>>(() => {
        const init: Record<number, boolean> = {};
        if (lesson) init[lesson.chapter_id] = true;
        return init;
    });

    const [answers, setAnswers] = useState<Record<string, string>>({});
    const [checkpointResponse, setCheckpointResponse] = useState('');
    const [confirmed, setConfirmed] = useState(false);
    const [submitting, setSubmitting] = useState(false);

    useEffect(() => {
        if (lesson) {
            setOpenChapters((prev) => ({ ...prev, [lesson.chapter_id]: true }));
            setAnswers({});
            setCheckpointResponse('');
            setConfirmed(false);
        }
    }, [lesson?.id]);

    const headings = useMemo(() => {
        if (!lesson) return [];
        return extractHeadings(lesson.content_md);
    }, [lesson?.content_md]);

    useEffect(() => {
        const sectionIds =
            lesson?.verification_type === 'none'
                ? headings.map((h) => h.id)
                : [...headings.map((h) => h.id), 'verifikasi-modul'];

        function onScroll() {
            const doc = document.documentElement;
            const total = doc.scrollHeight - window.innerHeight;
            if (total <= 0) {
                setReadingPct(100);
            } else {
                setReadingPct(Math.min(100, Math.max(0, Math.round((window.scrollY / total) * 100))));
            }

            if (sectionIds.length === 0) return;

            // If scrolled near the very bottom, activate the last existing section (Verifikasi Modul)
            if (total > 0 && window.innerHeight + window.scrollY >= doc.scrollHeight - 32) {
                for (let i = sectionIds.length - 1; i >= 0; i--) {
                    if (document.getElementById(sectionIds[i])) {
                        setActiveSectionId(sectionIds[i]);
                        return;
                    }
                }
            }

            const offsetThreshold = 136;
            let current = '';
            for (const id of sectionIds) {
                const el = document.getElementById(id);
                if (!el) continue;
                const top = el.getBoundingClientRect().top;
                if (top <= offsetThreshold) {
                    current = id;
                } else {
                    break;
                }
            }
            if (!current) {
                for (const id of sectionIds) {
                    if (document.getElementById(id)) {
                        current = id;
                        break;
                    }
                }
            }
            if (current) {
                setActiveSectionId(current);
            }
        }

        window.addEventListener('scroll', onScroll, { passive: true });
        onScroll();
        return () => window.removeEventListener('scroll', onScroll);
    }, [lesson?.id, headings]);

    useEffect(() => {
        function onKeyDown(e: KeyboardEvent) {
            if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
                e.preventDefault();
                setSearchOpen((v) => !v);
            }
            if (e.key === 'Escape') {
                setSearchOpen(false);
            }
        }
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, []);

    const allSearchLessons = useMemo(() => {
        const list: { chapter: SidebarChapter; lesson: SidebarLesson }[] = [];
        for (const ch of chapters) {
            for (const l of ch.lessons) {
                list.push({ chapter: ch, lesson: l });
            }
        }
        if (!searchQuery.trim()) return list.slice(0, 10);
        const q = searchQuery.toLowerCase();
        return list.filter(
            (item) =>
                item.lesson.title.toLowerCase().includes(q) ||
                item.chapter.title.toLowerCase().includes(q) ||
                `pertemuan ${item.chapter.meeting_number}`.includes(q),
        );
    }, [chapters, searchQuery]);

    const feedbackByQuestion = useMemo(() => {
        const map: Record<number, { correct: boolean; explanation: string }> = {};
        if (lastVerification?.feedback) {
            for (const item of lastVerification.feedback) {
                map[item.question_id] = item;
            }
        }
        return map;
    }, [lastVerification]);

    function handleVerifySubmit(e: FormEvent) {
        e.preventDefault();
        if (!lesson) return;
        setSubmitting(true);
        router.post(
            `/courses/${course.id}/lessons/${lesson.id}/verify`,
            {
                answers,
                checkpoint_response: checkpointResponse,
                confirmed,
            },
            {
                preserveScroll: true,
                onFinish: () => setSubmitting(false),
            },
        );
    }

    const sidebarContent = (
        <div className="flex h-full flex-col">
            <div className={`border-b p-4 ${dark ? 'border-[#1B342F]' : 'border-[#E7ECE9]'}`}>
                <div className="flex items-center justify-between text-xs font-semibold">
                    <span className={dark ? 'text-[#C6DBD5]' : 'text-slate-600'}>Progres Kelas</span>
                    <span className={`font-mono tabular-nums ${dark ? 'text-[#6EE7D4]' : 'text-[#0E4D45]'}`}>
                        {progress.percent}%
                    </span>
                </div>
                <div className={`mt-2 h-2 w-full overflow-hidden rounded-full ${dark ? 'bg-[#17302B]' : 'bg-[#ECF2F0]'}`}>
                    <div
                        className="h-full rounded-full bg-[#0E4D45] transition-all duration-500"
                        style={{ width: `${progress.percent}%` }}
                    />
                </div>
                <p className={`mt-1.5 text-[11px] tabular-nums ${dark ? 'text-[#89A89F]' : 'text-slate-500'}`}>
                    {progress.completed_required} dari {progress.total_required} modul wajib selesai
                </p>
            </div>

            <nav className="flex-1 space-y-1.5 overflow-y-auto p-3" aria-label="Daftar pertemuan">
                {chapters.map((ch) => {
                    const isOpen = !!openChapters[ch.id];
                    const chPct = ch.total_count > 0 ? Math.round((ch.completed_count / ch.total_count) * 100) : 0;
                    return (
                        <div
                            key={ch.id}
                            className={`rounded-2xl border ${
                                dark ? 'border-[#1B342F] bg-[#0E1D1A]' : 'border-[#E7ECE9] bg-white'
                            }`}
                        >
                            <button
                                type="button"
                                onClick={() =>
                                    setOpenChapters((prev) => ({ ...prev, [ch.id]: !prev[ch.id] }))
                                }
                                className="flex w-full items-start justify-between gap-2 px-3.5 py-3 text-left"
                            >
                                <div className="min-w-0 flex-1">
                                    <div className="flex items-center gap-1.5">
                                        <span className={`font-mono text-[10px] font-bold uppercase ${dark ? 'text-[#7FD1C4]' : 'text-[#0E4D45]'}`}>
                                            P{ch.meeting_number}
                                        </span>
                                        {!ch.is_unlocked && <Lock className="h-3 w-3 text-amber-500" />}
                                        {ch.chapter_type !== 'regular' && (
                                            <StatusBadge status={ch.chapter_type} />
                                        )}
                                    </div>
                                    <p
                                        className={`mt-0.5 text-xs font-semibold leading-snug ${
                                            dark ? 'text-[#E7F4F1]' : 'text-[#112420]'
                                        }`}
                                    >
                                        {ch.title}
                                    </p>
                                    <div className="mt-2 flex items-center gap-2">
                                        <div
                                            className={`h-1 flex-1 overflow-hidden rounded-full ${
                                                dark ? 'bg-[#17302B]' : 'bg-[#ECF2F0]'
                                            }`}
                                        >
                                            <div
                                                className="h-full rounded-full bg-[#0E4D45]"
                                                style={{ width: `${chPct}%` }}
                                            />
                                        </div>
                                        <span className="font-mono text-[10px] text-slate-400 tabular-nums">
                                            {ch.completed_count}/{ch.total_count}
                                        </span>
                                    </div>
                                </div>
                                {isOpen ? (
                                    <ChevronDown className="mt-0.5 h-4 w-4 shrink-0 text-slate-400" />
                                ) : (
                                    <ChevronRight className="mt-0.5 h-4 w-4 shrink-0 text-slate-400" />
                                )}
                            </button>

                            {isOpen && (
                                <div
                                    className={`space-y-1 border-t px-2 py-2 ${
                                        dark ? 'border-[#1B342F]' : 'border-[#F0F4F2]'
                                    }`}
                                >
                                    {ch.lessons.map((l) => {
                                        const isActive = lesson?.id === l.id;
                                        const isBlocked = !ch.is_unlocked || l.is_locked_by_quiz;
                                        return (
                                            <Link
                                                key={l.id}
                                                href={!isBlocked ? `/courses/${course.id}/learn/${l.slug}` : '#'}
                                                onClick={(e) => {
                                                    if (isBlocked) e.preventDefault();
                                                    else setSidebarOpen(false);
                                                }}
                                                className={`flex items-start gap-2 rounded-xl px-2.5 py-2 text-xs transition-colors ${
                                                    isActive
                                                        ? 'bg-[#0E4D45] font-semibold text-white'
                                                        : isBlocked
                                                          ? 'cursor-not-allowed text-slate-400'
                                                          : dark
                                                            ? 'text-[#C6DBD5] hover:bg-[#17302B]'
                                                            : 'text-slate-600 hover:bg-[#F5F6F1]'
                                                }`}
                                            >
                                                {l.is_completed ? (
                                                    <CheckCircle2
                                                        className={`mt-0.5 h-3.5 w-3.5 shrink-0 ${
                                                            isActive ? 'text-[#F6D87A]' : 'text-[#0E4D45]'
                                                        }`}
                                                    />
                                                ) : isBlocked ? (
                                                    <Lock className="mt-0.5 h-3.5 w-3.5 shrink-0 opacity-60" />
                                                ) : (
                                                    <Circle className="mt-0.5 h-3.5 w-3.5 shrink-0 opacity-50" />
                                                )}
                                                <span className="min-w-0 flex-1 leading-snug">
                                                    {l.title}
                                                    {l.track === 'extension' && (
                                                        <span
                                                            className={`ml-1.5 inline-block rounded-full px-1.5 py-0.5 text-[9px] font-bold ${
                                                                isActive
                                                                    ? 'bg-[#F6D87A] text-[#3B2E06]'
                                                                    : l.is_required
                                                                      ? 'bg-[#F6D87A] text-[#3B2E06]'
                                                                      : 'bg-[#ECF2F0] text-[#0E4D45]'
                                                            }`}
                                                        >
                                                            {l.is_required ? 'Ekstensi' : 'Bonus'}
                                                        </span>
                                                    )}
                                                </span>
                                            </Link>
                                        );
                                    })}
                                </div>
                            )}
                        </div>
                    );
                })}
            </nav>
        </div>
    );

    return (
        <div
            className={`min-h-screen transition-colors ${
                dark ? 'bg-[#091412] text-[#ECF2F0]' : 'bg-[#F5F6F1] text-[#112420]'
            }`}
        >
            <Head
                title={
                    lesson
                        ? `P${lesson.meeting_number}: ${lesson.title} — ${course.title}`
                        : course.title
                }
            />
            <ToastContainer flash={flash} />
            <header className="sticky top-0 z-40 border-b border-white/10 bg-gradient-to-r from-[#0E4D45] via-[#0F534A] to-[#0B3F39] text-white">
                <div className="mx-auto flex h-16 max-w-[1440px] items-center justify-between gap-3 px-4 sm:px-6">
                    <div className="flex min-w-0 items-center gap-3">
                        <button
                            type="button"
                            onClick={() => setSidebarOpen(true)}
                            aria-label="Buka daftar modul"
                            className="flex h-9 w-9 items-center justify-center rounded-full border border-white/15 bg-white/10 lg:hidden"
                        >
                            <Menu className="h-4 w-4" />
                        </button>
                        <Link
                            href="/dashboard"
                            className="inline-flex items-center gap-1.5 rounded-full bg-white/12 px-3 py-1.5 text-xs font-semibold text-white hover:bg-white/20"
                        >
                            <ArrowLeft className="h-3.5 w-3.5" />
                            <span className="hidden sm:inline">Kelas Saya</span>
                        </Link>
                        <div className="min-w-0">
                            <div className="flex items-center gap-2">
                                <span className="truncate text-sm font-semibold">{course.title}</span>
                                <span className="hidden rounded-full bg-[#F6D87A] px-2.5 py-0.5 font-mono text-[10px] font-bold text-[#3B2E06] sm:inline">
                                    {classroom.code}
                                </span>
                            </div>
                        </div>
                    </div>

                    <div className="flex items-center gap-2">
                        {lesson && (
                            <a
                                href={`/courses/${course.id}/lessons/${lesson.id}/playground`}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="inline-flex items-center gap-1.5 rounded-full bg-[#F6D87A] px-3.5 py-1.5 text-xs font-bold text-[#3B2E06] shadow-xs transition-colors hover:bg-[#E7C663]"
                            >
                                <Code2 className="h-3.5 w-3.5" />
                                <span>Live Playground</span>
                                <ExternalLink className="h-3 w-3 opacity-75" />
                            </a>
                        )}
                        <button
                            type="button"
                            onClick={() => setSearchOpen(true)}
                            className="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/10 px-3.5 py-1.5 text-xs text-white/85 hover:bg-white/18"
                        >
                            <Search className="h-3.5 w-3.5" />
                            <span className="hidden sm:inline">Cari materi...</span>
                            <kbd className="hidden rounded bg-white/15 px-1.5 py-0.5 font-mono text-[10px] sm:inline">
                                Ctrl+K
                            </kbd>
                        </button>
                        <button
                            type="button"
                            onClick={() => setDark((v) => !v)}
                            title="Ganti tema baca"
                            aria-label="Ganti tema baca"
                            className="flex h-9 w-9 items-center justify-center rounded-full border border-white/15 bg-white/10 hover:bg-white/18"
                        >
                            {dark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
                        </button>
                    </div>
                </div>
                <div className="h-[3px] w-full bg-white/10 xl:hidden">
                    <div className="h-full bg-[#F6D87A] transition-all" style={{ width: `${readingPct}%` }} />
                </div>
            </header>

            {sidebarOpen && (
                <div className="fixed inset-0 z-50 flex lg:hidden">
                    <div className="fixed inset-0 bg-black/45" onClick={() => setSidebarOpen(false)} />
                    <div
                        className={`relative z-10 flex w-80 max-w-[85vw] flex-col shadow-2xl ${
                            dark ? 'bg-[#0E1D1A]' : 'bg-white'
                        }`}
                    >
                        <div className="flex items-center justify-between border-b border-[#E7ECE9] px-4 py-3">
                            <span className="text-sm font-semibold">Daftar Pertemuan Praktik</span>
                            <button
                                type="button"
                                onClick={() => setSidebarOpen(false)}
                                className="rounded-full p-1 hover:bg-slate-100"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>
                        <div className="flex-1 overflow-hidden">{sidebarContent}</div>
                    </div>
                </div>
            )}

            <div className="mx-auto flex max-w-[1440px] items-start gap-6 px-4 py-7 sm:px-6 lg:px-8">
                <aside
                    className={`sticky top-[calc(4rem+1.75rem)] hidden max-h-[calc(100vh-4rem-3.5rem)] w-[300px] shrink-0 overflow-hidden rounded-[20px] border lg:flex lg:flex-col ${
                        dark
                            ? 'border-[#1B342F] bg-[#0E1D1A]'
                            : 'border-[#E7ECE9] bg-white shadow-[0_2px_12px_rgba(14,77,69,0.04)]'
                    }`}
                >
                    {sidebarContent}
                </aside>

                <main className="min-w-0 flex-1">
                    <div className="mx-auto max-w-[780px]">
                        {!lesson ? (
                            <div className="card-surface p-10 text-center">
                                {allLocked ? (
                                    <Lock className="mx-auto h-8 w-8 text-[#0E4D45]" />
                                ) : (
                                    <BookOpen className="mx-auto h-8 w-8 text-[#0E4D45]" />
                                )}
                                <p className="mt-3 text-sm font-semibold text-[#112420]">
                                    {allLocked
                                        ? 'Pertemuan praktik belum dibuka oleh dosen pengampu.'
                                        : 'Belum ada pertemuan praktik untuk mata kuliah ini.'}
                                </p>
                                <p className="mx-auto mt-1 max-w-md text-xs text-slate-500">
                                    {allLocked
                                        ? 'Materi sedang disiapkan dalam mode draft dan akan muncul otomatis setelah dosen membukanya.'
                                        : 'Dosen akan menambahkan pertemuan praktik di sini saat sesi praktikum dimulai.'}
                                </p>
                                <Link
                                    href="/dashboard"
                                    className="mt-5 inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                                >
                                    <ArrowLeft className="h-3.5 w-3.5" />
                                    <span>Kembali ke Kelas Saya</span>
                                </Link>
                            </div>
                        ) : (
                            <>
                                <article
                                    className={`rounded-[20px] border p-6 sm:p-8 ${
                                        dark
                                            ? 'border-[#1B342F] bg-[#0E1D1A]'
                                            : 'border-[#E7ECE9] bg-white shadow-[0_2px_12px_rgba(14,77,69,0.04)]'
                                    }`}
                                >
                                    <div className="flex flex-wrap items-center gap-2 text-xs">
                                        <span className="rounded-full bg-[#ECF2F0] px-3 py-1 font-semibold text-[#0E4D45]">
                                            Pertemuan {lesson.meeting_number} · {lesson.chapter_title}
                                        </span>
                                        <StatusBadge
                                            status={lesson.track}
                                            label={lesson.track === 'extension' ? 'Modul Ekstensi' : 'Materi Inti'}
                                        />
                                        <span
                                            className={`inline-flex items-center gap-1 ${
                                                dark ? 'text-[#9BB5AE]' : 'text-slate-500'
                                            }`}
                                        >
                                            <Clock className="h-3.5 w-3.5" />
                                            {lesson.estimated_minutes} menit
                                        </span>
                                        {lesson.is_completed && (
                                            <StatusBadge status="Selesai" label="Selesai Diverifikasi" />
                                        )}
                                    </div>

                                    <h1
                                        className={`mt-4 text-2xl font-bold tracking-tight sm:text-[28px] ${
                                            dark ? 'text-white' : 'text-[#112420]'
                                        }`}
                                    >
                                        {lesson.title}
                                    </h1>

                                    <div className="mt-5">
                                        <MarkdownContent
                                            content={lesson.content_md}
                                            dark={dark}
                                            allowCodeCopy={lesson.allow_code_copy}
                                        />
                                    </div>
                                </article>

                                {lesson.verification_type === 'none' ? (
                                    <section
                                        className={`mt-6 flex flex-wrap items-center justify-between gap-3 rounded-[20px] border p-5 sm:p-6 ${
                                            dark
                                                ? 'border-[#1B342F] bg-[#0E1D1A]'
                                                : 'border-[#E7ECE9] bg-white shadow-[0_2px_12px_rgba(14,77,69,0.04)]'
                                        }`}
                                    >
                                        {lesson.is_completed ? (
                                            <div className="flex items-center gap-2.5 text-xs font-semibold text-[#0E4D45]">
                                                <CheckCircle2 className="h-4 w-4 shrink-0" />
                                                <span>Modul ini sudah ditandai selesai pada progres kelas Anda.</span>
                                            </div>
                                        ) : (
                                            <>
                                                <p className={`text-xs ${dark ? 'text-[#9BB5AE]' : 'text-slate-600'}`}>
                                                    Modul ini tidak memiliki kuis verifikasi. Klik tombol di kanan jika Anda sudah selesai mempelajari &amp; mempraktikkannya.
                                                </p>
                                                <form onSubmit={handleVerifySubmit}>
                                                    <button
                                                        type="submit"
                                                        disabled={submitting}
                                                        className="rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-[#0B3E38] disabled:opacity-60"
                                                    >
                                                        {submitting ? 'Menyimpan...' : 'Tandai Selesai'}
                                                    </button>
                                                </form>
                                            </>
                                        )}
                                    </section>
                                ) : (
                                <section
                                    id="verifikasi-modul"
                                    className={`mt-6 rounded-[20px] border p-6 sm:p-7 ${
                                        dark
                                            ? 'border-[#1B342F] bg-[#0E1D1A]'
                                            : 'border-[#E7ECE9] bg-white shadow-[0_2px_12px_rgba(14,77,69,0.04)]'
                                    }`}
                                >
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <div>
                                            <h2
                                                className={`text-base font-semibold ${
                                                    dark ? 'text-white' : 'text-[#112420]'
                                                }`}
                                            >
                                                {lesson.verification_type === 'checkpoint'
                                                    ? 'Checkpoint Verifikasi Praktik'
                                                    : `Mini Kuis Verifikasi (${questions.length} Pertanyaan)`}
                                            </h2>
                                            <p
                                                className={`text-xs ${
                                                    dark ? 'text-[#9BB5AE]' : 'text-slate-500'
                                                }`}
                                            >
                                                Selesaikan verifikasi di bawah agar tombol selesai terbuka secara otomatis.
                                            </p>
                                        </div>
                                        {lesson.attempts_count > 0 && (
                                            <span className="rounded-full bg-[#ECF2F0] px-3 py-1 font-mono text-[11px] font-semibold text-[#0E4D45] tabular-nums">
                                                Percobaan: {lesson.attempts_count}x
                                            </span>
                                        )}
                                    </div>

                                    {lesson.is_completed ? (
                                        <div className="mt-4 flex items-center gap-2.5 rounded-2xl border border-[#0E4D45]/25 bg-[#ECF2F0] px-4 py-3 text-xs font-semibold text-[#0E4D45]">
                                            <CheckCircle2 className="h-4 w-4 shrink-0" />
                                            <span>
                                                Verifikasi lulus! Modul ini telah ditandai selesai pada progres kelas Anda.
                                            </span>
                                        </div>
                                    ) : course.require_quiz_to_advance ? (
                                        <div className="mt-4 flex items-center gap-2.5 rounded-2xl border border-[#E7C663] bg-[#FDF6DC] px-4 py-3 text-xs font-medium text-[#4A3A08]">
                                            <Lock className="h-4 w-4 shrink-0" />
                                            <span>
                                                Mode Ketat: Tombol <strong>Lanjut ke Berikutnya</strong> terkunci sampai Anda lulus
                                                verifikasi (skor minimum {lesson.min_quiz_score}%).
                                            </span>
                                        </div>
                                    ) : (
                                        <div
                                            className={`mt-4 flex items-center gap-2.5 rounded-2xl border px-4 py-3 text-xs font-medium ${
                                                dark
                                                    ? 'border-[#1E3B35] bg-[#122925] text-[#C6DBD5]'
                                                    : 'border-[#DCE4E0] bg-[#FAFBF9] text-slate-600'
                                            }`}
                                        >
                                            <BookOpen className="h-4 w-4 shrink-0 text-[#0E4D45]" />
                                            <span>
                                                Mode Fleksibel: Anda boleh lanjut ke modul berikutnya terlebih dahulu dan mengerjakan
                                                verifikasi ini kapan saja menyusul untuk menandai modul selesai (skor min.{' '}
                                                {lesson.min_quiz_score}%).
                                            </span>
                                        </div>
                                    )}

                                    <form onSubmit={handleVerifySubmit} className="mt-5 space-y-5">
                                        {lesson.verification_type === 'checkpoint' ? (
                                            <div className="space-y-4">
                                                {lesson.checkpoint_prompt && (
                                                    <p
                                                        className={`text-sm leading-relaxed ${
                                                            dark ? 'text-[#D9EBE6]' : 'text-slate-700'
                                                        }`}
                                                    >
                                                        {lesson.checkpoint_prompt}
                                                    </p>
                                                )}
                                                <textarea
                                                    rows={3}
                                                    required
                                                    value={checkpointResponse}
                                                    onChange={(e) => setCheckpointResponse(e.target.value)}
                                                    placeholder="Tempelkan tautan GitHub/Live Demo atau ringkasan hasil praktik Anda..."
                                                    className={`block w-full rounded-xl border px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:outline-none focus:ring-2 focus:ring-[#0E4D45]/15 ${
                                                        dark
                                                            ? 'border-[#1E3B35] bg-[#091412] text-white'
                                                            : 'border-[#DCE4E0] bg-[#FAFBF9] text-[#112420]'
                                                    }`}
                                                />
                                                <label className="flex items-start gap-2.5 text-xs">
                                                    <input
                                                        type="checkbox"
                                                        checked={confirmed}
                                                        onChange={(e) => setConfirmed(e.target.checked)}
                                                        className="mt-0.5 h-4 w-4 rounded border-slate-300 text-[#0E4D45] focus:ring-[#0E4D45]"
                                                    />
                                                    <span className={dark ? 'text-[#C6DBD5]' : 'text-slate-600'}>
                                                        Saya menyatakan telah mempraktikkan langkah pada modul ini secara mandiri.
                                                    </span>
                                                </label>
                                                {errors.checkpoint_response && (
                                                    <p className="text-xs font-medium text-red-600">
                                                        {errors.checkpoint_response}
                                                    </p>
                                                )}
                                            </div>
                                        ) : (
                                            <div className="space-y-5">
                                                {questions.map((q, qIdx) => {
                                                    const fb = feedbackByQuestion[q.id];
                                                    return (
                                                        <div
                                                            key={q.id}
                                                            className={`rounded-2xl border p-4 ${
                                                                fb
                                                                    ? fb.correct
                                                                        ? 'border-emerald-300 bg-emerald-50/40'
                                                                        : 'border-red-300 bg-red-50/40'
                                                                    : dark
                                                                      ? 'border-[#1B342F] bg-[#0B1815]'
                                                                      : 'border-[#E7ECE9] bg-[#FAFBF9]'
                                                            }`}
                                                        >
                                                            <p
                                                                className={`text-sm font-semibold ${
                                                                    dark ? 'text-white' : 'text-[#112420]'
                                                                }`}
                                                            >
                                                                {qIdx + 1}. {q.question_text}
                                                            </p>
                                                            <div className="mt-3 space-y-2">
                                                                {q.options.map((opt) => {
                                                                    const selected = answers[String(q.id)] === opt.key;
                                                                    return (
                                                                        <label
                                                                            key={opt.key}
                                                                            className={`flex cursor-pointer items-start gap-3 rounded-xl border px-3.5 py-2.5 text-xs transition-colors ${
                                                                                selected
                                                                                    ? 'border-[#0E4D45] bg-[#ECF2F0] font-semibold text-[#112420]'
                                                                                    : dark
                                                                                      ? 'border-[#1B342F] bg-[#0E1D1A] text-[#C6DBD5] hover:border-[#2A8C7E]'
                                                                                      : 'border-[#DCE4E0] bg-white text-slate-700 hover:border-[#0E4D45]/50'
                                                                            }`}
                                                                        >
                                                                            <input
                                                                                type="radio"
                                                                                name={`q_${q.id}`}
                                                                                value={opt.key}
                                                                                checked={selected}
                                                                                onChange={() =>
                                                                                    setAnswers((prev) => ({
                                                                                        ...prev,
                                                                                        [String(q.id)]: opt.key,
                                                                                    }))
                                                                                }
                                                                                className="mt-0.5 text-[#0E4D45] focus:ring-[#0E4D45]"
                                                                            />
                                                                            <span>
                                                                                <strong className="mr-1.5 uppercase">
                                                                                    {opt.key}.
                                                                                </strong>
                                                                                {opt.text}
                                                                            </span>
                                                                        </label>
                                                                    );
                                                                })}
                                                            </div>
                                                            {fb && fb.explanation && (
                                                                <p
                                                                    className={`mt-2.5 text-xs ${
                                                                        fb.correct ? 'text-[#0E4D45]' : 'text-red-700'
                                                                    }`}
                                                                >
                                                                    <strong>{fb.correct ? 'Benar:' : 'Petunjuk:'}</strong>{' '}
                                                                    {fb.explanation}
                                                                </p>
                                                            )}
                                                        </div>
                                                    );
                                                })}
                                                {errors.answers && (
                                                    <p className="text-xs font-medium text-red-600">{errors.answers}</p>
                                                )}
                                            </div>
                                        )}

                                        <button
                                            type="submit"
                                            disabled={submitting}
                                            className="rounded-full bg-[#0E4D45] px-6 py-2.5 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-[#0B3E38] disabled:opacity-60"
                                        >
                                            {submitting
                                                ? 'Memeriksa...'
                                                : lesson.verification_type === 'checkpoint'
                                                  ? 'Kirim Checkpoint & Tandai Selesai'
                                                  : 'Periksa Jawaban Mini Kuis'}
                                        </button>
                                    </form>
                                </section>
                                )}

                                <div className="mt-6 flex flex-wrap items-center justify-between gap-3">
                                    {prevLesson ? (
                                        <Link
                                            href={`/courses/${course.id}/learn/${prevLesson.slug}`}
                                            className={`inline-flex items-center gap-2 rounded-full border px-4 py-2.5 text-xs font-semibold ${
                                                dark
                                                    ? 'border-[#1B342F] bg-[#0E1D1A] text-white'
                                                    : 'border-[#DCE4E0] bg-white text-[#112420] hover:bg-[#FAFBF9]'
                                            }`}
                                        >
                                            <ArrowLeft className="h-3.5 w-3.5" />
                                            <span>Sebelumnya</span>
                                        </Link>
                                    ) : (
                                        <span />
                                    )}

                                    {lesson.is_completed ? (
                                        nextLesson ? (
                                            <Link
                                                href={`/courses/${course.id}/learn/${nextLesson.slug}`}
                                                className="inline-flex items-center gap-2 rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white shadow-sm hover:bg-[#0B3E38]"
                                            >
                                                <CheckCircle2 className="h-4 w-4 text-[#F6D87A]" />
                                                <span>Selesai · Lanjut ke Berikutnya</span>
                                                <ArrowRight className="h-3.5 w-3.5" />
                                            </Link>
                                        ) : (
                                            <Link
                                                href="/dashboard"
                                                className="inline-flex items-center gap-2 rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white"
                                            >
                                                <CheckCircle2 className="h-4 w-4 text-[#F6D87A]" />
                                                <span>Semua Modul Tuntas · Dashboard</span>
                                            </Link>
                                        )
                                    ) : !course.require_quiz_to_advance ? (
                                        nextLesson ? (
                                            <Link
                                                href={`/courses/${course.id}/learn/${nextLesson.slug}`}
                                                className="inline-flex items-center gap-2 rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white shadow-sm hover:bg-[#0B3E38]"
                                            >
                                                <span>Lanjut ke Berikutnya (Kuis Menyusul)</span>
                                                <ArrowRight className="h-3.5 w-3.5" />
                                            </Link>
                                        ) : (
                                            <Link
                                                href="/dashboard"
                                                className="inline-flex items-center gap-2 rounded-full border border-[#DCE4E0] bg-white px-5 py-2.5 text-xs font-semibold text-[#112420]"
                                            >
                                                <span>Kembali ke Dashboard</span>
                                            </Link>
                                        )
                                    ) : (
                                        <button
                                            type="button"
                                            disabled
                                            className="inline-flex cursor-not-allowed items-center gap-2 rounded-full bg-slate-200 px-5 py-2.5 text-xs font-semibold text-slate-500"
                                        >
                                            <Lock className="h-3.5 w-3.5" />
                                            <span>Wajib Lulus Kuis untuk Lanjut</span>
                                        </button>
                                    )}
                                </div>
                            </>
                        )}
                    </div>
                </main>

                <aside
                    className={`sticky top-[calc(4rem+1.75rem)] hidden max-h-[calc(100vh-4rem-3.5rem)] w-[240px] shrink-0 overflow-y-auto rounded-[20px] border p-5 xl:flex xl:flex-col ${
                        dark
                            ? 'border-[#1B342F] bg-[#0E1D1A]'
                            : 'border-[#E7ECE9] bg-white shadow-[0_2px_12px_rgba(14,77,69,0.04)]'
                    }`}
                >
                    <div>
                        <p className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                            On This Page
                        </p>
                        <div className="mt-3">
                            <div className="flex items-center justify-between text-[11px] font-medium">
                                <span className={dark ? 'text-[#9BB5AE]' : 'text-slate-500'}>Reading Progress</span>
                                <span className={`font-mono font-semibold tabular-nums ${dark ? 'text-[#7FD1C4]' : 'text-[#0E4D45]'}`}>
                                    {readingPct}%
                                </span>
                            </div>
                            <div
                                className={`mt-1.5 h-1.5 w-full overflow-hidden rounded-full ${
                                    dark ? 'bg-[#17302B]' : 'bg-[#ECF2F0]'
                                }`}
                            >
                                <div
                                    className="h-full rounded-full bg-[#0E4D45] transition-all"
                                    style={{ width: `${readingPct}%` }}
                                />
                            </div>
                        </div>

                        <ul
                            className={`mt-5 space-y-2 border-l pl-3 text-xs ${
                                dark ? 'border-[#1B342F]' : 'border-[#E7ECE9]'
                            }`}
                        >
                            {headings.map((h) => {
                                const isActive = activeSectionId === h.id;
                                return (
                                    <li key={h.id} className={h.level === 3 ? 'pl-2' : ''}>
                                        <a
                                            href={`#${h.id}`}
                                            onClick={() => setActiveSectionId(h.id)}
                                            className={`block leading-snug transition-colors ${
                                                isActive
                                                    ? dark
                                                        ? '-ml-[13px] border-l-2 border-[#7FD1C4] pl-[11px] font-bold text-[#7FD1C4]'
                                                        : '-ml-[13px] border-l-2 border-[#0E4D45] pl-[11px] font-bold text-[#0E4D45]'
                                                    : dark
                                                      ? 'text-[#9BB5AE] hover:text-white'
                                                      : 'text-slate-600 hover:text-[#0E4D45]'
                                            }`}
                                        >
                                            {h.text}
                                        </a>
                                    </li>
                                );
                            })}
                            {lesson?.verification_type !== 'none' && (
                            <li>
                                <a
                                    href="#verifikasi-modul"
                                    onClick={() => setActiveSectionId('verifikasi-modul')}
                                    className={`block leading-snug transition-colors ${
                                        activeSectionId === 'verifikasi-modul'
                                            ? dark
                                                ? '-ml-[13px] border-l-2 border-[#F6D87A] pl-[11px] font-bold text-[#F6D87A]'
                                                : '-ml-[13px] border-l-2 border-[#0E4D45] pl-[11px] font-bold text-[#0E4D45]'
                                            : dark
                                              ? 'text-[#9BB5AE] hover:text-[#F6D87A]'
                                              : 'text-slate-600 hover:text-[#0E4D45]'
                                    }`}
                                >
                                    Verifikasi Modul
                                </a>
                            </li>
                            )}
                        </ul>

                        <div className="mt-6 flex items-center justify-between border-t border-[#E7ECE9] pt-4 text-[11px] text-slate-500">
                            <button
                                type="button"
                                onClick={() => window.scrollTo({ top: 0, behavior: 'smooth' })}
                                className="inline-flex items-center gap-1 hover:text-[#0E4D45]"
                            >
                                <ArrowUp className="h-3 w-3" /> Top
                            </button>
                            <button
                                type="button"
                                onClick={() =>
                                    window.scrollTo({ top: document.documentElement.scrollHeight, behavior: 'smooth' })
                                }
                                className="inline-flex items-center gap-1 hover:text-[#0E4D45]"
                            >
                                Bottom <ArrowDown className="h-3 w-3" />
                            </button>
                        </div>
                    </div>
                </aside>
            </div>

            {searchOpen && (
                <div className="fixed inset-0 z-50 flex items-start justify-center bg-black/45 px-4 pt-20">
                    <div className="card-surface w-full max-w-lg overflow-hidden text-[#112420]">
                        <div className="flex items-center gap-2.5 border-b border-[#EEF2EF] px-4 py-3">
                            <Search className="h-4 w-4 text-slate-400" />
                            <input
                                type="text"
                                autoFocus
                                value={searchQuery}
                                onChange={(e) => setSearchQuery(e.target.value)}
                                placeholder="Cari judul pertemuan atau modul..."
                                className="flex-1 bg-transparent text-sm focus:outline-none"
                            />
                            <button
                                type="button"
                                onClick={() => setSearchOpen(false)}
                                className="rounded-full p-1 text-slate-400 hover:bg-slate-100"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>
                        <div className="max-h-80 divide-y divide-[#F0F4F2] overflow-y-auto">
                            {allSearchLessons.length === 0 ? (
                                <p className="px-5 py-8 text-center text-xs text-slate-500">
                                    Materi tidak ditemukan.
                                </p>
                            ) : (
                                allSearchLessons.map(({ chapter, lesson: l }) => (
                                    <Link
                                        key={l.id}
                                        href={`/courses/${course.id}/learn/${l.slug}`}
                                        onClick={() => setSearchOpen(false)}
                                        className="flex items-center justify-between px-4 py-3 hover:bg-[#F5F6F1]"
                                    >
                                        <div>
                                            <p className="text-xs font-semibold text-[#112420]">{l.title}</p>
                                            <p className="text-[11px] text-slate-500">
                                                Pertemuan {chapter.meeting_number} · {chapter.title}
                                            </p>
                                        </div>
                                        {l.is_completed && <CheckCircle2 className="h-4 w-4 text-[#0E4D45]" />}
                                    </Link>
                                ))
                            )}
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
