import { Link, usePage } from '@inertiajs/react';
import {
    AlertTriangle,
    ArrowRight,
    BookOpen,
    Calendar,
    CheckCircle2,
    Circle,
    Sparkles,
    Trophy,
} from 'lucide-react';

import { StatusBadge } from '../components/StatusBadge';
import { AppLayout } from '../layouts/AppLayout';
import type { Classroom, CourseProgressSummary, SharedPageProps } from '../types/app';

interface StudentCourseCard {
    id: number;
    code: string | null;
    title: string;
    schedule_text: string | null;
    curriculum_track: string;
    community_link: string | null;
    lecturer_name: string;
    curriculum_title: string;
    progress: CourseProgressSummary;
}

interface Props {
    classroom: Classroom | null;
    courses: StudentCourseCard[];
}

export default function StudentDashboard({ classroom, courses }: Props) {
    const user = usePage<SharedPageProps>().props.auth.user;

    return (
        <AppLayout
            heroEyebrow={
                classroom
                    ? `Kelas ${classroom.code} · ${classroom.study_program} · ${classroom.academic_term}`
                    : 'Portal Praktik Mandiri'
            }
            heroTitle={user?.name ?? 'Mahasiswa'}
            heroActions={
                <>
                    <Link
                        href="/showcases/create"
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                    >
                        <Sparkles className="h-3.5 w-3.5" />
                        <span>Kirim Showcase</span>
                    </Link>
                    <Link
                        href="/leaderboard"
                        className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                    >
                        <Trophy className="h-3.5 w-3.5" />
                        <span>Leaderboard Kelas</span>
                    </Link>
                </>
            }
        >
            {user?.must_change_password && (
                <div className="mb-5 flex flex-col items-start justify-between gap-3 rounded-2xl border border-[#E7C663] bg-[#FDF6DC] px-5 py-4 text-xs text-[#4A3A08] sm:flex-row sm:items-center">
                    <div className="flex items-start gap-2.5">
                        <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-[#8A6D10]" />
                        <div>
                            <span className="font-bold">Ganti Password Awal Anda:</span> Saat ini akun masih
                            menggunakan NIM sebagai password default. Segera ubah demi keamanan progres Anda.
                        </div>
                    </div>
                    <Link
                        href="/password/change"
                        className="shrink-0 rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                    >
                        Ubah Sekarang
                    </Link>
                </div>
            )}

            {courses.length === 0 ? (
                <div className="card-surface p-10 text-center">
                    <BookOpen className="mx-auto h-10 w-10 text-[#0E4D45]/50" />
                    <h2 className="mt-3 text-base font-semibold text-[#112420]">
                        Belum Ada Mata Kuliah di Kelas Anda
                    </h2>
                    <p className="mt-1 text-xs text-slate-500">
                        Hubungi dosen pengampu untuk menautkan mata kuliah pada kelas Anda.
                    </p>
                </div>
            ) : (
                <div className="space-y-6">
                    {courses.map((course, idx) => (
                        <div
                            key={course.id}
                            className={`card-surface animate-card stagger-${(idx % 6) + 1} overflow-hidden p-6 sm:p-7`}
                        >
                            <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                                <div className="flex flex-col justify-between rounded-2xl bg-gradient-to-br from-[#0E4D45] via-[#125A51] to-[#0B3E38] p-6 text-white lg:col-span-4">
                                    <div>
                                        <div className="flex items-center justify-between gap-2">
                                            <span className="rounded-full bg-white/15 px-3 py-1 font-mono text-[11px] font-semibold">
                                                {classroom?.code ?? 'KELAS'}
                                            </span>
                                            {course.code && (
                                                <span className="font-mono text-[11px] text-white/70">
                                                    {course.code}
                                                </span>
                                            )}
                                        </div>
                                        <h2 className="mt-5 text-xl font-bold tracking-tight">
                                            {course.title}
                                        </h2>
                                        <p className="mt-1.5 text-xs text-white/75">{course.lecturer_name}</p>
                                    </div>
                                    <div className="mt-6 border-t border-white/15 pt-4 text-xs text-white/80">
                                        <div className="flex items-center gap-2">
                                            <Calendar className="h-3.5 w-3.5" />
                                            <span>{course.schedule_text ?? 'Jadwal sesuai portal'}</span>
                                        </div>
                                    </div>
                                </div>

                                <div className="flex flex-col justify-between lg:col-span-8">
                                    <div>
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <div className="flex items-center gap-2">
                                                <StatusBadge status={course.curriculum_track} />
                                                <span className="text-xs text-slate-500">
                                                    {course.curriculum_title}
                                                </span>
                                            </div>
                                            <span className="font-mono text-sm font-bold text-[#0E4D45] tabular-nums">
                                                {course.progress.percent}%
                                            </span>
                                        </div>

                                        <p className="mt-3 text-xs font-medium text-slate-600 tabular-nums">
                                            <strong className="text-[#112420]">
                                                {course.progress.completed_required}
                                            </strong>{' '}
                                            dari{' '}
                                            <strong className="text-[#112420]">
                                                {course.progress.total_required}
                                            </strong>{' '}
                                            modul wajib telah selesai
                                            {course.progress.bonus_completed > 0 && (
                                                <span className="ml-2 rounded-full bg-[#F6D87A] px-2.5 py-0.5 text-[11px] font-semibold text-[#3B2E06]">
                                                    +{course.progress.bonus_completed} Bonus
                                                </span>
                                            )}
                                        </p>

                                        <div className="mt-2 h-2.5 w-full overflow-hidden rounded-full bg-[#ECF2F0]">
                                            <div
                                                className="h-full rounded-full bg-[#0E4D45] transition-all duration-500"
                                                style={{ width: `${course.progress.percent}%` }}
                                            />
                                        </div>

                                        <div className="mt-5 flex flex-wrap items-center gap-3">
                                            <Link
                                                href={`/courses/${course.id}/learn`}
                                                className="inline-flex items-center gap-2 rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-[#0B3E38]"
                                            >
                                                <BookOpen className="h-4 w-4" />
                                                <span>
                                                    {course.progress.completed_required > 0
                                                        ? 'Lanjutkan Belajar'
                                                        : 'Mulai Praktik Mandiri'}
                                                </span>
                                                <ArrowRight className="h-3.5 w-3.5" />
                                            </Link>
                                            <Link
                                                href="/showcases/create"
                                                className="inline-flex items-center gap-2 rounded-full border border-[#DCE4E0] bg-white px-4 py-2.5 text-xs font-semibold text-[#112420] hover:bg-[#FAFBF9]"
                                            >
                                                <Sparkles className="h-3.5 w-3.5 text-[#0E4D45]" />
                                                <span>Kirim Proyek Showcase</span>
                                            </Link>
                                        </div>
                                    </div>

                                    <div className="mt-6 rounded-2xl border border-[#E7ECE9] bg-[#FAFBF9] p-4">
                                        <p className="text-xs font-semibold text-[#112420]">
                                            Checklist Kesiapan Praktik
                                        </p>
                                        {course.progress.active_meetings_count === 0 ? (
                                            <p className="mt-2 text-xs text-slate-500">
                                                Belum ada pertemuan praktik yang ditambahkan oleh dosen untuk mata kuliah ini.
                                            </p>
                                        ) : (
                                            <div className="mt-3 grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                                                <CheckItem
                                                    done={
                                                        course.progress.active_meetings_count > 0 &&
                                                        course.progress.completed_meetings ===
                                                            course.progress.active_meetings_count
                                                    }
                                                    title={`Pertemuan Praktik (${course.progress.completed_meetings}/${course.progress.active_meetings_count} tuntas)`}
                                                    desc="Selesaikan seluruh pertemuan praktik yang tersedia"
                                                />
                                                {course.progress.has_pre_uts_lessons && (
                                                    <CheckItem
                                                        done={course.progress.pre_uts_done}
                                                        title="Modul Pra-UTS (Pertemuan 1–7)"
                                                        desc="Tuntaskan seluruh modul praktik sebelum UTS"
                                                    />
                                                )}
                                                {course.progress.has_post_uts_lessons && (
                                                    <CheckItem
                                                        done={course.progress.post_uts_done}
                                                        title="Modul Pasca-UTS (Pertemuan 9–14)"
                                                        desc="Tuntaskan seluruh modul praktik setelah UTS"
                                                    />
                                                )}
                                                <CheckItem
                                                    done={course.progress.has_showcase}
                                                    title="Menambahkan Proyek Showcase"
                                                    desc="Upload tautan Demo Live & GitHub"
                                                />
                                                {course.curriculum_track === 'full' && (
                                                    <CheckItem
                                                        done={course.progress.extension_done}
                                                        title="Tantangan Ekstensi"
                                                        desc="Wajib untuk jalur lengkap kelas Anda"
                                                    />
                                                )}
                                            </div>
                                        )}
                                    </div>
                                </div>
                            </div>
                        </div>
                    ))}
                </div>
            )}
        </AppLayout>
    );
}

function CheckItem({ done, title, desc }: { done: boolean; title: string; desc: string }) {
    return (
        <div className="flex items-start gap-2.5">
            {done ? (
                <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-[#0E4D45]" />
            ) : (
                <Circle className="mt-0.5 h-4 w-4 shrink-0 text-slate-300" />
            )}
            <div>
                <p className={`text-xs font-semibold ${done ? 'text-[#0E4D45]' : 'text-[#112420]'}`}>
                    {title}
                </p>
                <p className="text-[11px] text-slate-500">{desc}</p>
            </div>
        </div>
    );
}
