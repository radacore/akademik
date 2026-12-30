import { Form, Link } from '@inertiajs/react';
import { ArrowLeft, BookOpen, ChevronDown, ChevronUp, SlidersHorizontal } from 'lucide-react';
import { useState } from 'react';

import { AppLayout } from '../../../layouts/AppLayout';
import type { Classroom } from '../../../types/app';

interface CurriculumOpt {
    id: number;
    title: string;
    version: string;
}

interface CourseModel {
    id: number;
    classroom_id: number;
    curriculum_id: number;
    code: string | null;
    title: string;
    schedule_text: string | null;
    curriculum_track: string;
    community_link: string | null;
    show_leaderboard: boolean;
    is_published: boolean;
    require_quiz_to_advance: boolean;
}

interface Props {
    course: CourseModel | null;
    classes: Classroom[];
    curriculums: CurriculumOpt[];
    selectedClassroomID: number;
}

const DAYS = ['Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu'];
const ZONES = ['WITA', 'WIB', 'WIT'];

function parseSchedule(raw?: string | null): {
    day: string;
    start: string;
    end: string;
    zone: string;
} {
    if (!raw || raw.trim() === '') {
        return { day: '', start: '08:00', end: '10:30', zone: 'WITA' };
    }
    const match =
        /^(Senin|Selasa|Rabu|Kamis|Jumat|Sabtu),?\s*(\d{2}:\d{2})\s*[–-]\s*(\d{2}:\d{2})(?:\s*(WITA|WIB|WIT))?/i.exec(
            raw.trim(),
        );
    if (!match) {
        return { day: '', start: '08:00', end: '10:30', zone: 'WITA' };
    }
    const matchedDay = DAYS.find((d) => d.toLowerCase() === match[1].toLowerCase()) ?? '';
    const matchedZone = ZONES.find((z) => z === (match[4] ?? 'WITA').toUpperCase()) ?? 'WITA';
    return {
        day: matchedDay,
        start: match[2],
        end: match[3],
        zone: matchedZone,
    };
}

export default function CoursesForm({ course, classes, curriculums, selectedClassroomID }: Props) {
    const isEdit = course !== null;
    const defaultCurr = course?.curriculum_id ? String(course.curriculum_id) : '__new__';

    const initialSched = parseSchedule(course?.schedule_text);
    const [curriculumChoice, setCurriculumChoice] = useState<string>(defaultCurr);
    const [schedDay, setSchedDay] = useState<string>(initialSched.day);
    const [schedStart, setSchedStart] = useState<string>(initialSched.start);
    const [schedEnd, setSchedEnd] = useState<string>(initialSched.end);
    const [schedZone, setSchedZone] = useState<string>(initialSched.zone);

    const [curriculumTrack, setCurriculumTrack] = useState<string>(
        course?.curriculum_track ?? 'core',
    );
    const [requireQuiz, setRequireQuiz] = useState<boolean>(
        course?.require_quiz_to_advance ?? false,
    );
    const [isPublished, setIsPublished] = useState<boolean>(course?.is_published ?? true);
    const [showLeaderboard, setShowLeaderboard] = useState<boolean>(
        course?.show_leaderboard ?? true,
    );
    const [showAdvanced, setShowAdvanced] = useState<boolean>(isEdit);

    const isCreatingNewCurriculum = !isEdit && curriculumChoice === '__new__';
    const formattedSchedule =
        schedDay && schedStart && schedEnd
            ? `${schedDay}, ${schedStart} – ${schedEnd} ${schedZone}`
            : '';

    return (
        <AppLayout
            heroEyebrow="Manajemen Mata Kuliah per Kelas"
            heroTitle={isEdit ? `Edit ${course.title}` : 'Buat Mata Kuliah Baru'}
            heroActions={
                <Link
                    href="/admin/courses"
                    className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                >
                    <ArrowLeft className="h-3.5 w-3.5" />
                    <span>Kembali</span>
                </Link>
            }
        >
            <div className="mx-auto max-w-2xl">
                <div className="card-surface animate-card stagger-1 p-7">
                    <div className="flex items-center gap-3">
                        <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                            <BookOpen className="h-5 w-5" />
                        </span>
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">
                                Konfigurasi Mata Kuliah
                            </h2>
                            <p className="text-xs text-slate-500">
                                Isi data inti mata kuliah. Pertemuan praktik dapat ditambahkan kapan saja setelah mata kuliah dibuat.
                            </p>
                        </div>
                    </div>

                    <Form
                        action={isEdit ? `/admin/courses/${course.id}` : '/admin/courses'}
                        method={isEdit ? 'put' : 'post'}
                        className="mt-6 space-y-5"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label
                                        htmlFor="title"
                                        className="block text-xs font-semibold text-slate-700"
                                    >
                                        Nama Mata Kuliah
                                    </label>
                                    <input
                                        id="title"
                                        name="title"
                                        type="text"
                                        required
                                        defaultValue={course?.title ?? ''}
                                        placeholder="Contoh: Pemrograman Web Front End"
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                    />
                                    {errors.title && (
                                        <p className="mt-1 text-xs text-red-600">{errors.title}</p>
                                    )}
                                </div>

                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label
                                            htmlFor="classroom_id"
                                            className="block text-xs font-semibold text-slate-700"
                                        >
                                            Kelas Tujuan
                                        </label>
                                        <select
                                            id="classroom_id"
                                            name="classroom_id"
                                            required
                                            defaultValue={
                                                course?.classroom_id ??
                                                (selectedClassroomID || classes[0]?.id || '')
                                            }
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        >
                                            {classes.map((c) => (
                                                <option key={c.id} value={c.id}>
                                                    {c.code} — {c.study_program}
                                                </option>
                                            ))}
                                        </select>
                                    </div>

                                    <div>
                                        <label
                                            htmlFor="curriculum_selector"
                                            className="block text-xs font-semibold text-slate-700"
                                        >
                                            Sumber Materi Pertemuan
                                        </label>
                                        <select
                                            id="curriculum_selector"
                                            value={curriculumChoice}
                                            onChange={(e) => setCurriculumChoice(e.target.value)}
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        >
                                            {!isEdit && (
                                                <option value="__new__">
                                                    + Materi Baru (Khusus MK Ini)
                                                </option>
                                            )}
                                            {curriculums.map((cur) => (
                                                <option key={cur.id} value={String(cur.id)}>
                                                    Berbagi: {cur.title}
                                                </option>
                                            ))}
                                        </select>
                                        <input
                                            type="hidden"
                                            name="curriculum_id"
                                            value={isCreatingNewCurriculum ? '0' : curriculumChoice}
                                        />
                                        <input
                                            type="hidden"
                                            name="create_new_curriculum"
                                            value={isCreatingNewCurriculum ? 'true' : 'false'}
                                        />
                                        {errors.curriculum_id && (
                                            <p className="mt-1 text-xs text-red-600">
                                                {errors.curriculum_id}
                                            </p>
                                        )}
                                    </div>
                                </div>

                                {isCreatingNewCurriculum && (
                                    <p className="-mt-2 text-[11px] text-slate-500">
                                        Paket materi baru dimulai kosong (0 pertemuan). Anda cukup menambahkan pertemuan saat ada sesi praktik.
                                    </p>
                                )}

                                <div>
                                    <label className="block text-xs font-semibold text-slate-700">
                                        Jadwal Perkuliahan{' '}
                                        <span className="font-normal text-slate-400">(opsional)</span>
                                    </label>
                                    <div className="mt-1.5 grid grid-cols-1 gap-2.5 sm:grid-cols-4">
                                        <select
                                            aria-label="Hari kuliah"
                                            value={schedDay}
                                            onChange={(e) => setSchedDay(e.target.value)}
                                            className={`rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none ${
                                                !schedDay ? 'sm:col-span-4 text-slate-500' : ''
                                            }`}
                                        >
                                            <option value="">— Tanpa Jadwal —</option>
                                            {DAYS.map((d) => (
                                                <option key={d} value={d}>
                                                    {d}
                                                </option>
                                            ))}
                                        </select>

                                        {schedDay && (
                                            <>
                                                <input
                                                    aria-label="Jam mulai"
                                                    type="time"
                                                    value={schedStart}
                                                    onChange={(e) => setSchedStart(e.target.value)}
                                                    className="rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2.5 font-mono text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                                />
                                                <input
                                                    aria-label="Jam selesai"
                                                    type="time"
                                                    value={schedEnd}
                                                    onChange={(e) => setSchedEnd(e.target.value)}
                                                    className="rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2.5 font-mono text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                                />
                                                <select
                                                    aria-label="Zona waktu"
                                                    value={schedZone}
                                                    onChange={(e) => setSchedZone(e.target.value)}
                                                    className="rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                                >
                                                    {ZONES.map((z) => (
                                                        <option key={z} value={z}>
                                                            {z}
                                                        </option>
                                                    ))}
                                                </select>
                                            </>
                                        )}
                                    </div>
                                    <input
                                        type="hidden"
                                        name="schedule_text"
                                        value={formattedSchedule}
                                    />
                                    {formattedSchedule && (
                                        <p className="mt-1.5 text-[11px] text-slate-500">
                                            Tersimpan sebagai:{' '}
                                            <span className="font-semibold text-[#0E4D45]">
                                                {formattedSchedule}
                                            </span>
                                        </p>
                                    )}
                                </div>

                                {/* Hidden inputs to always submit advanced settings even when collapsed */}
                                <input type="hidden" name="curriculum_track" value={curriculumTrack} />
                                {requireQuiz && (
                                    <input type="hidden" name="require_quiz_to_advance" value="true" />
                                )}
                                {isEdit && isPublished && (
                                    <input type="hidden" name="is_published" value="true" />
                                )}
                                {isEdit && showLeaderboard && (
                                    <input type="hidden" name="show_leaderboard" value="true" />
                                )}

                                <div className="rounded-2xl border border-[#E7ECE9] bg-[#FAFBF9]">
                                    <button
                                        type="button"
                                        onClick={() => setShowAdvanced((v) => !v)}
                                        className="flex w-full items-center justify-between gap-2 px-4 py-3 text-left text-xs font-semibold text-slate-700 hover:text-[#0E4D45]"
                                    >
                                        <span className="inline-flex items-center gap-2">
                                            <SlidersHorizontal className="h-3.5 w-3.5 text-[#0E4D45]" />
                                            <span>
                                                Pengaturan Lanjutan{' '}
                                                <span className="font-normal text-slate-400">
                                                    (Jalur Kurikulum &amp; Aturan Kuis)
                                                </span>
                                            </span>
                                        </span>
                                        {showAdvanced ? (
                                            <ChevronUp className="h-4 w-4 text-slate-400" />
                                        ) : (
                                            <ChevronDown className="h-4 w-4 text-slate-400" />
                                        )}
                                    </button>

                                    {showAdvanced && (
                                        <div className="space-y-4 border-t border-[#E7ECE9] px-4 py-4">
                                            <div>
                                                <label
                                                    htmlFor="curriculum_track_ui"
                                                    className="block text-xs font-semibold text-slate-700"
                                                >
                                                    Target Jalur Kurikulum
                                                </label>
                                                <select
                                                    id="curriculum_track_ui"
                                                    value={curriculumTrack}
                                                    onChange={(e) => setCurriculumTrack(e.target.value)}
                                                    className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-white px-3.5 py-2 text-xs focus:border-[#0E4D45] focus:outline-none"
                                                >
                                                    <option value="core">
                                                        Jalur Inti (Default — Cukup Modul Inti)
                                                    </option>
                                                    <option value="full">
                                                        Lengkap (+Ekstensi — Wajib Inti &amp; Ekstensi)
                                                    </option>
                                                </select>
                                            </div>

                                            <label className="flex cursor-pointer items-start gap-2.5 text-xs select-none">
                                                <input
                                                    type="checkbox"
                                                    checked={requireQuiz}
                                                    onChange={(e) => setRequireQuiz(e.target.checked)}
                                                    className="mt-0.5 h-4 w-4 rounded border-slate-300 accent-[#0E4D45]"
                                                />
                                                <span>
                                                    <strong className="text-[#112420]">
                                                        Wajibkan Mini Kuis sebelum lanjut ke modul berikutnya
                                                    </strong>
                                                    <span className="mt-0.5 block text-[11px] text-slate-500">
                                                        Pengaturan ini juga bisa diubah kapan saja dari halaman Detail Mata Kuliah.
                                                    </span>
                                                </span>
                                            </label>

                                            {isEdit && (
                                                <div className="flex flex-wrap gap-5 border-t border-[#EEF2EF] pt-3 text-xs text-slate-600">
                                                    <label className="flex cursor-pointer items-center gap-2 select-none">
                                                        <input
                                                            type="checkbox"
                                                            checked={isPublished}
                                                            onChange={(e) => setIsPublished(e.target.checked)}
                                                            className="h-4 w-4 rounded border-slate-300 accent-[#0E4D45]"
                                                        />
                                                        <span>Publikasikan ke Mahasiswa</span>
                                                    </label>
                                                    <label className="flex cursor-pointer items-center gap-2 select-none">
                                                        <input
                                                            type="checkbox"
                                                            checked={showLeaderboard}
                                                            onChange={(e) =>
                                                                setShowLeaderboard(e.target.checked)
                                                            }
                                                            className="h-4 w-4 rounded border-slate-300 accent-[#0E4D45]"
                                                        />
                                                        <span>Tampilkan Leaderboard Kelas</span>
                                                    </label>
                                                </div>
                                            )}
                                        </div>
                                    )}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-full bg-[#0E4D45] px-5 py-3 text-sm font-semibold text-white shadow-sm transition-colors hover:bg-[#0B3E38] disabled:opacity-60"
                                >
                                    {processing
                                        ? 'Menyimpan...'
                                        : isEdit
                                          ? 'Simpan Perubahan'
                                          : 'Buat Mata Kuliah'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </AppLayout>
    );
}
