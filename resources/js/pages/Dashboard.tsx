import { Link, router, usePage } from '@inertiajs/react';
import {
    ArrowUpRight,
    BookOpen,
    BookPlus,
    Download,
    GraduationCap,
    Layers,
    Plus,
    Sparkles,
    Upload,
    Users,
} from 'lucide-react';
import { type FormEvent, useState } from 'react';

import { Modal } from '../components/Modal';
import { StatusBadge } from '../components/StatusBadge';
import { AppLayout } from '../layouts/AppLayout';
import type { SharedPageProps } from '../types/app';

interface LecturerClassCard {
    id: number;
    code: string;
    name: string;
    study_program: string;
    cohort_year: number;
    academic_term: string;
    student_count: number;
    course_count: number;
}

interface LecturerCourseRow {
    id: number;
    title: string;
    code: string | null;
    schedule_text: string | null;
    curriculum_track: string;
    classroom_id: number;
    classroom_code: string;
    study_program: string;
    curriculum_id: number;
    curriculum_title: string;
    chapter_count: number;
    student_count: number;
    showcase_count: number;
    avg_percent: number;
}

interface Props {
    stats: {
        total_classes: number;
        total_courses: number;
        total_students: number;
        pending_showcases: number;
        total_curriculums: number;
    };
    classes: LecturerClassCard[];
    courses: LecturerCourseRow[];
}

export default function Dashboard({ stats, classes, courses }: Props) {
    const page = usePage<SharedPageProps>();
    const user = page.props.auth.user;
    const errors = (page.props.errors ?? {}) as Record<string, string>;

    const [showQuickMeeting, setShowQuickMeeting] = useState(false);
    const [targetCourseId, setTargetCourseId] = useState<string>(() => (courses[0] ? String(courses[0].id) : ''));
    const [meetingNumber, setMeetingNumber] = useState('1');
    const [meetingTitle, setMeetingTitle] = useState('');
    const [meetingType, setMeetingType] = useState<'regular' | 'uts' | 'uas'>('regular');
    const [initialLessonTitle, setInitialLessonTitle] = useState('');
    const [isUnlocked, setIsUnlocked] = useState(false);
    const [submittingMeeting, setSubmittingMeeting] = useState(false);

    function handleQuickMeetingSubmit(e: FormEvent) {
        e.preventDefault();
        if (!targetCourseId) return;
        setSubmittingMeeting(true);
        router.post(
            `/admin/courses/${targetCourseId}/chapters`,
            {
                meeting_number: Number(meetingNumber),
                title: meetingTitle,
                chapter_type: meetingType,
                is_unlocked: isUnlocked,
                initial_lesson_title: initialLessonTitle,
                initial_lesson_track: 'core',
                initial_lesson_verification: 'checkpoint',
            },
            {
                onFinish: () => setSubmittingMeeting(false),
            },
        );
    }

    const setupSteps = [
        {
            num: 1,
            title: 'Buat Kelas',
            desc: 'Pisahkan tiap angkatan & prodi (mis. AK 24, AS 25)',
            done: stats.total_classes > 0,
            href: '/admin/classes/create',
        },
        {
            num: 2,
            title: 'Buat Mata Kuliah',
            desc: 'Tautkan mata kuliah kelas ke 1 Paket Materi bersama',
            done: stats.total_courses > 0,
            href: '/admin/courses/create',
        },
        {
            num: 3,
            title: 'Import Mahasiswa',
            desc: 'Unggah CSV Nama & NIM langsung ke kelas tujuan',
            done: stats.total_students > 0,
            href: classes[0] ? `/admin/classes/${classes[0].id}/import` : '/admin/classes',
        },
    ];

    return (
        <AppLayout
            heroEyebrow="Dashboard Dosen Pengampu"
            heroTitle={user?.name ?? 'Dosen Pengampu'}
            heroActions={
                <>
                    <Link
                        href="/admin/classes/create"
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                    >
                        <Plus className="h-3.5 w-3.5" />
                        <span>Buat Kelas</span>
                    </Link>
                    <Link
                        href="/admin/courses/create"
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                    >
                        <BookOpen className="h-3.5 w-3.5" />
                        <span>Buat Mata Kuliah</span>
                    </Link>
                    {courses.length > 0 && (
                        <button
                            type="button"
                            onClick={() => setShowQuickMeeting(true)}
                            className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                        >
                            <BookPlus className="h-3.5 w-3.5" />
                            <span>Buat Pertemuan Praktik</span>
                        </button>
                    )}
                </>
            }
        >
            <Modal
                open={showQuickMeeting && courses.length > 0}
                onClose={() => setShowQuickMeeting(false)}
                title="Buat Pertemuan Praktik Cepat"
                subtitle="Pilih mata kuliah tujuan, tentukan nomor pertemuan praktik, lalu simpan."
                maxWidth="lg"
                icon={
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                        <BookPlus className="h-5 w-5" />
                    </span>
                }
            >
                <form onSubmit={handleQuickMeetingSubmit} className="space-y-4">
                    <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-12">
                        <div className="sm:col-span-6">
                            <label className="block text-xs font-semibold text-slate-700">Mata Kuliah Tujuan</label>
                            <select
                                required
                                value={targetCourseId}
                                onChange={(e) => setTargetCourseId(e.target.value)}
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 text-xs focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                            >
                                {courses.map((co) => (
                                    <option key={co.id} value={String(co.id)}>
                                        {co.classroom_code} — {co.title}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div className="sm:col-span-3">
                            <label className="block text-xs font-semibold text-slate-700">Pertemuan ke-</label>
                            <input
                                type="number"
                                min={1}
                                max={32}
                                required
                                value={meetingNumber}
                                onChange={(e) => setMeetingNumber(e.target.value)}
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 font-mono text-xs font-semibold text-[#0E4D45] focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                            />
                            {errors.meeting_number && (
                                <p className="mt-1 text-[11px] text-red-600">{errors.meeting_number}</p>
                            )}
                        </div>
                        <div className="sm:col-span-3">
                            <label className="block text-xs font-semibold text-slate-700">Jenis</label>
                            <select
                                value={meetingType}
                                onChange={(e) => setMeetingType(e.target.value as 'regular' | 'uts' | 'uas')}
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-2.5 py-2 text-xs"
                            >
                                <option value="regular">Reguler</option>
                                <option value="uts">UTS</option>
                                <option value="uas">UAS</option>
                            </select>
                        </div>
                        <div className="sm:col-span-12">
                            <label className="block text-xs font-semibold text-slate-700">Judul Pertemuan</label>
                            <input
                                type="text"
                                required
                                value={meetingTitle}
                                onChange={(e) => setMeetingTitle(e.target.value)}
                                placeholder="Misal: Praktik REST API & Fetch"
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                            />
                        </div>
                        <div className="sm:col-span-12">
                            <label className="block text-xs font-semibold text-slate-700">
                                Judul Modul Awal (Opsional)
                            </label>
                            <input
                                type="text"
                                value={initialLessonTitle}
                                onChange={(e) => setInitialLessonTitle(e.target.value)}
                                placeholder="Kosongkan jika modul akan ditambahkan di halaman mata kuliah"
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-xs focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                            />
                        </div>
                    </div>

                    <label className="flex cursor-pointer items-center gap-2 text-xs text-slate-700 select-none">
                        <input
                            type="checkbox"
                            checked={isUnlocked}
                            onChange={(e) => setIsUnlocked(e.target.checked)}
                            className="h-4 w-4 rounded border-slate-300 accent-[#0E4D45]"
                        />
                        <span>Langsung buka untuk mahasiswa (default: Draft / Terkunci dulu)</span>
                    </label>

                    <div className="flex items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            onClick={() => setShowQuickMeeting(false)}
                            className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={submittingMeeting}
                            className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white shadow-sm hover:bg-[#0B3E38] disabled:opacity-50"
                        >
                            {submittingMeeting ? 'Menyimpan...' : 'Buat Pertemuan'}
                        </button>
                    </div>
                </form>
            </Modal>
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <KPICard
                    href="/admin/classes"
                    icon={<GraduationCap className="h-[18px] w-[18px]" />}
                    value={stats.total_classes}
                    badge="Terpisah"
                    label="Kelas Aktif"
                    stagger="stagger-1"
                />
                <KPICard
                    href="/admin/courses"
                    icon={<BookOpen className="h-[18px] w-[18px]" />}
                    value={stats.total_courses}
                    badge={`${stats.total_curriculums} Materi`}
                    label="Mata Kuliah Berjalan"
                    stagger="stagger-2"
                />
                <KPICard
                    href="/admin/students"
                    icon={<Users className="h-[18px] w-[18px]" />}
                    value={stats.total_students}
                    badge="Login NIM"
                    label="Mahasiswa Terdaftar"
                    stagger="stagger-3"
                />
                <KPICard
                    href="/showcases"
                    icon={<Sparkles className="h-[18px] w-[18px]" />}
                    value={stats.pending_showcases}
                    badge={stats.pending_showcases > 0 ? 'Review' : 'Aman'}
                    amber={stats.pending_showcases > 0}
                    label="Showcase Menunggu Review"
                    stagger="stagger-4"
                />
            </div>

            <div className="card-surface animate-card stagger-5 mt-5 p-5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                        <h2 className="text-sm font-semibold text-[#112420]">
                            Alur Pengelolaan Kelas Mandiri (Tanpa Kelas Gabungan)
                        </h2>
                        <p className="text-xs text-slate-500">
                            Buat kelas terpisah, tautkan mata kuliah ke paket materi bersama, lalu import NIM ke kelas.
                        </p>
                    </div>
                </div>
                <ol className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-3">
                    {setupSteps.map((step) => (
                        <li key={step.num}>
                            <Link
                                href={step.href}
                                className={`block rounded-2xl border p-4 transition-colors ${
                                    step.done
                                        ? 'border-[#0E4D45]/25 bg-[#ECF2F0]/60 hover:bg-[#ECF2F0]'
                                        : 'border-[#E7ECE9] bg-[#FAFBF9] hover:border-[#0E4D45]'
                                }`}
                            >
                                <div className="flex items-center gap-2.5">
                                    <span
                                        className={`flex h-6 w-6 items-center justify-center rounded-full text-xs font-bold ${
                                            step.done
                                                ? 'bg-[#0E4D45] text-white'
                                                : 'bg-[#F6D87A] text-[#3B2E06]'
                                        }`}
                                    >
                                        {step.num}
                                    </span>
                                    <span className="text-sm font-semibold text-[#112420]">{step.title}</span>
                                </div>
                                <p className="mt-2 text-xs text-slate-600">{step.desc}</p>
                            </Link>
                        </li>
                    ))}
                </ol>
            </div>

            <div className="mt-6 grid grid-cols-1 gap-5 lg:grid-cols-12">
                <section className="card-surface p-6 lg:col-span-5">
                    <div className="flex items-center justify-between">
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">Daftar Kelas</h2>
                            <p className="text-xs text-slate-500">Klik kelas untuk import NIM &amp; kelola MK</p>
                        </div>
                        <Link
                            href="/admin/classes"
                            className="text-xs font-semibold text-[#0E4D45] hover:underline"
                        >
                            Semua Kelas
                        </Link>
                    </div>
                    <div className="mt-4 space-y-3">
                        {classes.map((cl) => (
                            <div
                                key={cl.id}
                                className="flex items-center justify-between gap-3 rounded-2xl border border-[#E7ECE9] bg-[#FAFBF9] p-4"
                            >
                                <div>
                                    <div className="flex items-center gap-2">
                                        <span className="font-semibold text-[#112420]">{cl.code}</span>
                                        <span className="rounded-full bg-[#ECF2F0] px-2.5 py-0.5 text-[11px] font-semibold text-[#0E4D45]">
                                            {cl.study_program}
                                        </span>
                                    </div>
                                    <p className="mt-1 text-xs text-slate-500 tabular-nums">
                                        {cl.student_count} mahasiswa · {cl.course_count} mata kuliah · {cl.academic_term}
                                    </p>
                                </div>
                                <div className="flex items-center gap-2">
                                    <Link
                                        href={`/admin/classes/${cl.id}/import`}
                                        title="Import CSV Mahasiswa"
                                        className="flex h-9 w-9 items-center justify-center rounded-full border border-[#DCE4E0] bg-white text-[#0E4D45] hover:bg-[#ECF2F0]"
                                    >
                                        <Upload className="h-4 w-4" />
                                    </Link>
                                    <Link
                                        href={`/admin/classes/${cl.id}`}
                                        className="flex h-9 w-9 items-center justify-center rounded-full bg-[#0E4D45] text-white hover:bg-[#0B3E38]"
                                    >
                                        <ArrowUpRight className="h-4 w-4" />
                                    </Link>
                                </div>
                            </div>
                        ))}
                    </div>
                </section>

                <section className="card-surface overflow-hidden lg:col-span-7">
                    <div className="flex items-center justify-between border-b border-[#EEF2EF] px-6 py-4">
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">
                                Monitoring Progres per Mata Kuliah
                            </h2>
                            <p className="text-xs text-slate-500">
                                Rata-rata penyelesaian modul terverifikasi Mini Kuis per kelas
                            </p>
                        </div>
                        <Link
                            href="/admin/curriculums"
                            className="inline-flex items-center gap-1.5 rounded-full bg-[#ECF2F0] px-3.5 py-1.5 text-xs font-semibold text-[#0E4D45]"
                        >
                            <Layers className="h-3.5 w-3.5" />
                            <span>Paket Materi</span>
                        </Link>
                    </div>
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-[#EEF2EF] text-sm">
                            <thead className="bg-[#FAFBF9] text-left text-xs font-semibold text-slate-500">
                                <tr>
                                    <th className="px-6 py-3">Mata Kuliah &amp; Kelas</th>
                                    <th className="px-4 py-3">Jalur</th>
                                    <th className="px-4 py-3">Rata-Rata</th>
                                    <th className="px-6 py-3 text-right">Aksi</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#F0F4F2]">
                                {courses.map((co) => (
                                    <tr key={co.id} className="hover:bg-[#F5F6F1]/70">
                                        <td className="px-6 py-3.5">
                                            <Link
                                                href={`/admin/courses/${co.id}`}
                                                className="font-semibold text-[#112420] hover:text-[#0E4D45]"
                                            >
                                                {co.title}
                                            </Link>
                                            <p className="text-xs text-slate-500">
                                                {co.classroom_code} ({co.study_program}) · {co.student_count} mhs · {co.chapter_count} pertemuan praktik
                                            </p>
                                        </td>
                                        <td className="px-4 py-3.5">
                                            <StatusBadge status={co.curriculum_track} />
                                        </td>
                                        <td className="px-4 py-3.5">
                                            <div className="flex items-center gap-2">
                                                <div className="h-2 w-20 overflow-hidden rounded-full bg-[#ECF2F0]">
                                                    <div
                                                        className="h-full rounded-full bg-[#0E4D45]"
                                                        style={{ width: `${co.avg_percent}%` }}
                                                    />
                                                </div>
                                                <span className="font-mono text-xs font-semibold tabular-nums">
                                                    {co.avg_percent}%
                                                </span>
                                            </div>
                                        </td>
                                        <td className="px-6 py-3.5 text-right whitespace-nowrap">
                                            <div className="inline-flex items-center gap-2">
                                                <a
                                                    href={`/admin/courses/${co.id}/export`}
                                                    title="Export Rekap CSV"
                                                    className="inline-flex h-8 w-8 items-center justify-center rounded-full border border-[#DCE4E0] text-slate-600 hover:border-[#0E4D45] hover:text-[#0E4D45]"
                                                >
                                                    <Download className="h-3.5 w-3.5" />
                                                </a>
                                                <Link
                                                    href={`/admin/courses/${co.id}`}
                                                    className="rounded-full bg-[#ECF2F0] px-3.5 py-1.5 text-xs font-semibold text-[#0E4D45] hover:bg-[#DCEBE6]"
                                                >
                                                    Pantau
                                                </Link>
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </section>
            </div>
        </AppLayout>
    );
}

function KPICard({
    href,
    icon,
    value,
    badge,
    amber,
    label,
    stagger,
}: {
    href: string;
    icon: React.ReactNode;
    value: number;
    badge: string;
    amber?: boolean;
    label: string;
    stagger: string;
}) {
    return (
        <Link
            href={href}
            className={`card-surface animate-card ${stagger} group flex flex-col justify-between p-5 transition-transform hover:-translate-y-0.5`}
        >
            <div className="flex items-center justify-between">
                <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                    {icon}
                </span>
                <span className="flex h-8 w-8 items-center justify-center rounded-full border border-[#E7ECE9] text-slate-500 transition-colors group-hover:border-[#0E4D45] group-hover:text-[#0E4D45]">
                    <ArrowUpRight className="h-4 w-4" />
                </span>
            </div>
            <div className="mt-4">
                <div className="flex items-center gap-2">
                    <span className="text-[28px] leading-none font-bold tracking-tight text-[#112420] tabular-nums">
                        {value}
                    </span>
                    <span
                        className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
                            amber ? 'bg-[#F6D87A] text-[#3B2E06]' : 'bg-[#0E4D45] text-white'
                        }`}
                    >
                        {badge}
                    </span>
                </div>
                <p className="mt-2 text-xs font-medium text-slate-500">{label}</p>
            </div>
        </Link>
    );
}
